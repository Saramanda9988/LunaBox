import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:lunabox_mobile/features/library/library.dart';
import 'package:lunabox_mobile/stores/stores.dart';

void main() {
  test(
    'Search, subject detail and cover downloads share the versioned mobile UA',
    () async {
      final directory = await Directory.systemTemp.createTemp('lunabox-covers');
      addTearDown(() => directory.delete(recursive: true));
      final calls = <http.Request>[];
      final client = MobileHttpClient(
        MockClient((r) async {
          calls.add(r);
          expect(
            r.headers['user-agent'],
            'Saramanda9988/LunaBox/2.3.4 (mobile) (https://github.com/Saramanda9988/LunaBox)',
          );
          final fixture = switch (r.url.path) {
            '/kana/vn' => 'vndb',
            '/v0/search/subjects' => 'bangumi_search',
            '/v0/subjects/73' => 'bangumi_detail',
            _ => null,
          };
          if (fixture == null) {
            return http.Response.bytes([1, 2, 3], 200);
          }
          return http.Response.bytes(
            await File('test/fixtures/$fixture.json').readAsBytes(),
            200,
          );
        }),
        version: Future.value('2.3.4'),
      );
      addTearDown(client.close);
      final vn = (await VndbClient(client).search('Moon')).single;
      expect((vn.id, vn.name, vn.source), ('v42', 'Moon Garden', 'vndb'));
      expect(vn.released, '2023-05-12');
      expect(vn.cover, 'https://example.org/v42.jpg');
      expect(vn.aliases, ['月の庭']);
      expect(vn.nsfw, isTrue);
      expect(vn.rating, 8.4);
      expect(vn.company, 'Studio Blue');
      expect(vn.screenshots, hasLength(2));
      expect(vn.screenshots[0].url, 'https://example.org/s1.jpg');
      expect(vn.screenshots[0].thumbnailUrl, 'https://example.org/s1_t.jpg');
      expect(vn.screenshots[0].nsfw, isFalse);
      expect(vn.screenshots[1].url, 'https://example.org/s2.jpg');
      expect(vn.screenshots[1].nsfw, isTrue);
      expect(calls.first.method, 'POST');
      expect(jsonDecode(calls.first.body)['filters'], ['search', '=', 'Moon']);
      expect(
        jsonDecode(calls.first.body)['fields'],
        contains('screenshots.url'),
      );
      final bg = BangumiClient(client);
      final summary = (await bg.search('月')).single;
      expect((summary.id, summary.source), ('73', 'bangumi'));
      expect(summary.aliases, ['月の庭']);
      expect(summary.cover, 'https://example.org/small.jpg');
      expect(jsonDecode(calls[1].body), {
        'keyword': '月',
        'filter': {
          'type': [4],
        },
      });
      final detail = await bg.detail(summary.id);
      expect(detail.name, '月之庭');
      expect(detail.company, 'Studio Blue');
      expect(detail.nsfw, isTrue);
      expect(detail.rating, 8.1);
      expect(detail.summary, '夏日故事。');
      expect(detail.cover, 'https://example.org/full.jpg');
      expect(calls[2].method, 'GET');
      final cover = await CoverCache(
        client,
        directory: () async => directory,
      ).download(detail.cover);
      expect(await File(cover).readAsBytes(), [1, 2, 3]);
      expect(calls.last.url.toString(), detail.cover);
    },
  );
}
