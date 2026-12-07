import 'dart:convert';
import 'dart:io';

import 'package:http/http.dart' as http;

String mobileUserAgent(String version) =>
    'Saramanda9988/LunaBox/$version (mobile) (https://github.com/Saramanda9988/LunaBox)';

class MobileHttpClient extends http.BaseClient {
  MobileHttpClient(this.inner, {required this.version});
  final http.Client inner;
  final Future<String> version;
  @override
  Future<http.StreamedResponse> send(http.BaseRequest request) async {
    request.headers['User-Agent'] = mobileUserAgent(await version);
    return inner.send(request).timeout(const Duration(seconds: 20));
  }

  @override
  void close() => inner.close();
}

typedef Json = Map<String, dynamic>;

class Metadata {
  const Metadata({
    required this.id,
    required this.name,
    required this.source,
    this.aliases = const [],
    this.cover = '',
    this.company = '',
    this.summary = '',
    this.released = '',
    this.rating,
    this.nsfw = false,
  });
  final String id, name, source, cover, company, summary, released;
  final List<String> aliases;
  final double? rating;
  final bool nsfw;
}

void checkResponse(http.Response response) {
  if (response.statusCode < 200 || response.statusCode >= 300) {
    throw HttpException(
      'HTTP ${response.statusCode}',
      uri: response.request?.url,
    );
  }
}

Json _json(http.Response response) {
  checkResponse(response);
  return jsonDecode(utf8.decode(response.bodyBytes)) as Json;
}

class VndbClient {
  VndbClient(this.client);
  final http.Client client;
  Future<List<Metadata>> search(String query) async {
    final response = await client.post(
      Uri.https('api.vndb.org', '/kana/vn'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode({
        'filters': ['search', '=', query],
        'fields': 'title, alttitle, released, developers.name, image.url, image.sexual, description, rating',
      }),
    );
    return [
      for (final row in (_json(response)['results'] as List).cast<Json>())
        parse(row),
    ];
  }

  static Metadata parse(Json row) {
    final image = row['image'] as Json?;
    final alt = row['alttitle'] as String?;
    final rating = row['rating'] as num?;
    return Metadata(
      id: row['id'] as String,
      name: row['title'] as String,
      source: 'vndb',
      aliases: [if (alt != null && alt.isNotEmpty) alt],
      cover: image?['url'] ?? '',
      nsfw: (image?['sexual'] as num? ?? 0) >= 1,
      rating: rating == null ? null : rating / 10,
      company: (row['developers'] as List? ?? [])
          .map((d) => d['name'])
          .join(', '),
      released: row['released'] ?? '',
      summary: row['description'] ?? '',
    );
  }
}

class BangumiClient {
  BangumiClient(this.client);
  final http.Client client;
  Future<List<Metadata>> search(String query) async {
    final response = await client.post(
      Uri.https('api.bgm.tv', '/v0/search/subjects'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode({
        'keyword': query,
        'filter': {
          'type': [4],
        },
      }),
    );
    return [
      for (final row in (_json(response)['data'] as List).cast<Json>())
        parse(row),
    ];
  }

  Future<Metadata> detail(String id) async => parse(
    _json(await client.get(Uri.https('api.bgm.tv', '/v0/subjects/$id'))),
  );
  static Metadata parse(Json row) {
    final original = row['name'] as String;
    final localized = row['name_cn'] as String? ?? '';
    final images = row['images'] as Json?;
    final companies = <String>[];
    for (final field in (row['infobox'] as List? ?? []).cast<Json>()) {
      if (!['开发', '开发商', '游戏开发商'].contains(field['key'])) {
        continue;
      }
      final value = field['value'];
      if (value is String) {
        companies.add(value);
      }
      if (value is List) {
        companies.addAll(
          value.whereType<Json>().map((v) => v['v']).whereType<String>(),
        );
      }
    }
    return Metadata(
      id: row['id'].toString(),
      name: localized.isEmpty ? original : localized,
      source: 'bangumi',
      aliases: [if (localized.isNotEmpty && original != localized) original],
      company: companies.join(', '),
      released: row['date'] ?? '',
      summary: row['summary'] ?? '',
      nsfw: row['nsfw'] ?? false,
      cover: images?['large'] ?? images?['common'] ?? '',
      rating: (row['rating']?['score'] as num?)?.toDouble(),
    );
  }
}
