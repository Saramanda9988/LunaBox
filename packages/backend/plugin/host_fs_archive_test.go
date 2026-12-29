package plugin

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func TestFSBinaryRoundTrip(t *testing.T) {
	mgr := startTestManager(t, map[string]string{
		"binary": `export async function apply(ctx) {
  const expected = [0, 128, 255, 1];
  const backing = new Uint8Array([10, ...expected, 20]);
  const inputs = [
    expected, new Uint8Array(expected), new Uint8Array(expected).buffer,
    backing.subarray(1, 5), new DataView(backing.buffer, 1, 4),
    Buffer.from(expected), new Uint16Array(new Uint8Array(expected).buffer)
  ];
  const path = ctx.paths.data + '/nested/raw.bin';
  for (const [i, input] of inputs.entries()) {
    await ctx.fs.writeBytes(path, input);
    const bytes = await ctx.fs.readBytes(path);
    if (!(bytes instanceof Uint8Array) || bytes.join() !== expected.join()) {
      throw new Error('binary input ' + i + ': ' + bytes);
    }
  }
  const pending = ctx.fs.writeBytes(path, backing.subarray(1, 5));
  backing.fill(42);
  await pending;
  for (const invalid of [[256], [-1], [0.5], [null], ['1'], [NaN], 'text', {}]) {
    await ctx.fs.writeBytes(path, invalid).then(() => { throw new Error('invalid input accepted'); }, () => {});
  }
  await ctx.fs.writeBytes(path + '.empty', []);
  const empty = await ctx.fs.readBytes(path + '.empty');
  if (!(empty instanceof Uint8Array) || empty.length !== 0) throw new Error('empty file');
  await ctx.fs.readBytes(path + '.missing').then(() => { throw new Error('missing file'); }, () => {});
}`,
	}, []string{"binary"})
	enableTestPlugin(t, mgr, "binary")
	data, err := os.ReadFile(filepath.Join(mgr.activePlugin("binary").DataDir, "nested", "raw.bin"))
	if err != nil || !bytes.Equal(data, []byte{0, 128, 255, 1}) {
		t.Fatalf("on disk: %x, %v", data, err)
	}
}

func TestFSCopyRename(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "src")
	if err := os.MkdirAll(filepath.Join(src, "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(src, "nested", "file")
	if err := os.WriteFile(file, []byte("contents"), 0o751); err != nil {
		t.Fatal(err)
	}
	mgr := startTestManager(t, map[string]string{
		"copy": `export async function apply(ctx) {
  const root = ` + jsonString(root) + `;
  const dir = root + '/src', file = dir + '/nested/file';
  for (const [from, to] of [[file, file], [dir, dir], [dir, dir + '/sub/copy']]) {
    await ctx.fs.copy(from, to).then(() => { throw new Error('self copy accepted'); }, () => {});
  }
  await ctx.fs.copy(file, root + '/new/file');
  await ctx.fs.copy(dir, root + '/new/dir');
  await ctx.fs.rename(root + '/new/file', root + '/moved/file');
  await ctx.fs.rename(root + '/new/dir', root + '/moved/dir');
  if (await ctx.fs.exists(root + '/new/file') || await ctx.fs.exists(root + '/new/dir')) {
    throw new Error('rename left source behind');
  }
}`,
	}, []string{"copy"})
	enableTestPlugin(t, mgr, "copy")
	for _, name := range []string{"src/nested/file", "moved/file", "moved/dir/nested/file"} {
		path := filepath.Join(root, name)
		data, err := os.ReadFile(path)
		if err != nil || string(data) != "contents" {
			t.Fatalf("%s: %q, %v", name, data, err)
		}
		if info, err := os.Stat(path); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0o751 {
			t.Fatalf("permissions for %s: %v, %v", name, info, err)
		}
	}
	if _, err := os.Stat(filepath.Join(src, "sub")); !os.IsNotExist(err) {
		t.Fatalf("self copy created a directory: %v", err)
	}
	alias := filepath.Join(root, "alias")
	if err := os.Symlink(filepath.Join(src, "nested"), alias); err == nil {
		if err := copyPluginPath(src, filepath.Join(alias, "sub")); err == nil {
			t.Fatal("self copy through symlink accepted")
		}
	}
}

func TestArchiveRoundTrip(t *testing.T) {
	mgr := startTestManager(t, map[string]string{
		"archive": `export async function apply(ctx) {
  const root = ctx.paths.data;
  const source = root + '/src';
  await ctx.fs.writeBytes(source + '/nested/data.bin', [0, 128, 255]);
  await ctx.fs.writeFile(source + '/text', 'hello');
  for (const [name, input, entry] of [['dir', source, 'nested/data.bin'], ['file', source + '/nested/data.bin', 'data.bin']]) {
    const zip = root + '/out/' + name + '.zip';
    const { size } = await ctx.archive.zip(input, zip);
    if (size <= 0 || size !== (await ctx.fs.stat(zip)).size) throw new Error('invalid zip size');
    const dest = root + '/extracted/' + name;
    const { extracted } = await ctx.archive.extract(zip, dest);
    if (!extracted || (await ctx.fs.readBytes(dest + '/' + entry)).join() !== '0,128,255') {
      throw new Error('failed to restore ' + name);
    }
  }
  if (await ctx.fs.readFile(root + '/extracted/dir/text') !== 'hello') throw new Error('missing text');
}`,
	}, []string{"archive"})
	enableTestPlugin(t, mgr, "archive")
}

type mockWatch struct {
	ctx    context.Context
	root   string
	opts   FileWatchOptions
	events chan []FileWatchEvent
}

type mockFileWatcher chan mockWatch

func (m mockFileWatcher) Watch(ctx context.Context, root string, opts FileWatchOptions) (<-chan []FileWatchEvent, error) {
	events := make(chan []FileWatchEvent, 2)
	m <- mockWatch{ctx, root, opts, events}
	return events, nil
}

func TestFSWatchBridge(t *testing.T) {
	mgr := startTestManager(t, map[string]string{
		"watch": `export function apply(ctx) {
  const stop = ctx.fs.watch('first', events => {
    ctx.storage.set('events', events);
    stop();
    stop();
  }, { recursive: true, debounceMs: 25, ignore: ['node_modules', '.git'] });
  ctx.fs.watch('second', () => {});
}`,
	}, []string{"watch"})
	watcher := make(mockFileWatcher, 2)
	mgr.SetFileWatcher(watcher)
	enableTestPlugin(t, mgr, "watch")
	if len(watcher) != 2 {
		t.Fatalf("watch count: %d", len(watcher))
	}
	first, second := <-watcher, <-watcher
	if first.root != "first" || !first.opts.Recursive || first.opts.DebounceMs != 25 ||
		!slices.Equal(first.opts.Ignore, []string{"node_modules", ".git"}) || second.root != "second" {
		t.Fatalf("watch options: %+v, %+v", first, second)
	}
	want := []FileWatchEvent{{Path: "new", Kind: "rename", IsDir: true}, {Path: "new/file", Kind: "write"}}
	first.events <- want
	first.events <- []FileWatchEvent{{Path: ".", Kind: "hint"}}
	select {
	case <-first.ctx.Done():
	case <-time.After(3 * time.Second):
		t.Fatal("disposer did not stop watcher")
	}
	var got []FileWatchEvent
	if err := json.Unmarshal(waitStorage(t, mgr, "watch", "events"), &got); err != nil || !slices.Equal(got, want) {
		t.Fatalf("watch batch: %+v, %v", got, err)
	}
	if second.ctx.Err() != nil {
		t.Fatal("disposer stopped another watch")
	}
	if err := mgr.Disable("watch"); err != nil {
		t.Fatal(err)
	}
	if second.ctx.Err() == nil {
		t.Fatal("plugin unload left a watch running")
	}
}

func TestFSWatchFallback(t *testing.T) {
	root := t.TempDir()
	mgr := startTestManager(t, map[string]string{
		"poll": `export function apply(ctx) {
  const root = ` + jsonString(root) + `;
  ctx.fs.watch(root, events => {
    for (const event of events) ctx.storage.set(event.kind + ':' + event.path, event.is_dir === true);
  }, { recursive: true, ignore: ['.git', 'node_modules', 'nested/cache', '*.tmp'] });
  ctx.fs.watch(root + '/nested/file', events => {
    for (const event of events) ctx.storage.set('file:' + event.kind, event.path);
  });
}`,
	}, []string{"poll"})
	enableTestPlugin(t, mgr, "poll")
	for _, name := range []string{".git/x", "nested/node_modules/x", "nested/cache/x", "test.tmp", "nested/file"} {
		target := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte("a"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	check := func(key, want string) {
		t.Helper()
		if got := string(waitStorage(t, mgr, "poll", key)); got != want {
			t.Fatalf("%s: got %s, want %s", key, got, want)
		}
	}
	check("create:nested", "true")
	check("create:nested/file", "false")
	check("file:create", `"."`)
	file := filepath.Join(root, "nested", "file")
	if err := os.WriteFile(file, []byte("longer"), 0o644); err != nil {
		t.Fatal(err)
	}
	check("write:nested/file", "false")
	check("file:write", `"."`)
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	check("remove:nested/file", "false")
	check("file:remove", `"."`)
	for _, name := range []string{".git", "nested/node_modules", "nested/cache", "test.tmp"} {
		if _, ok := mgr.activePlugin("poll").storage.Get("create:" + name); ok {
			t.Errorf("received ignored entry %s", name)
		}
	}
}

func TestFSWatchPollingDebounceAndCancel(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		batches, err := (pollingFileWatcher{}).Watch(ctx, root, FileWatchOptions{DebounceMs: 200})
		if err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		for _, name := range []string{"sub/hidden", "first", "second"} {
			if err := os.WriteFile(filepath.Join(root, name), []byte(name), 0o644); err != nil {
				t.Fatal(err)
			}
			time.Sleep(100 * time.Millisecond)
			synctest.Wait()
		}
		select {
		case events := <-batches:
			t.Fatalf("early batch: %+v", events)
		default:
		}
		select {
		case events := <-batches:
			if len(events) != 2 || !slices.Contains(events, FileWatchEvent{Path: "first", Kind: "create"}) ||
				!slices.Contains(events, FileWatchEvent{Path: "second", Kind: "create"}) {
				t.Fatalf("unexpected non-recursive batch: %+v", events)
			}
		case <-time.After(time.Second):
			t.Fatal("missing batch")
		}
		cancel()
		if _, ok := <-batches; ok {
			t.Fatal("polling continued after cancellation")
		}
	})
}
