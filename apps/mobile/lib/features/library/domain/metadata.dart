import 'dart:convert';

class GameScreenshot {
  const GameScreenshot({
    required this.url,
    this.thumbnailUrl,
    this.nsfw = false,
  });

  final String url;
  final String? thumbnailUrl;
  final bool nsfw;

  String get displayThumbnailUrl =>
      (thumbnailUrl != null && thumbnailUrl!.isNotEmpty) ? thumbnailUrl! : url;

  Map<String, dynamic> toJson() => {
    'url': url,
    if (thumbnailUrl != null && thumbnailUrl!.isNotEmpty)
      'thumbnail': thumbnailUrl,
    if (nsfw) 'nsfw': true,
  };

  static List<GameScreenshot> decodeList(String raw) {
    if (raw.trim().isEmpty) return const [];
    try {
      final decoded = jsonDecode(raw);
      if (decoded is! List) return const [];
      final items = <GameScreenshot>[];
      for (final entry in decoded) {
        if (entry is String && entry.trim().isNotEmpty) {
          items.add(GameScreenshot(url: entry.trim()));
        } else if (entry is Map) {
          final url = entry['url'];
          if (url is String && url.trim().isNotEmpty) {
            final thumb = entry['thumbnail'];
            items.add(
              GameScreenshot(
                url: url.trim(),
                thumbnailUrl: thumb is String && thumb.trim().isNotEmpty
                    ? thumb.trim()
                    : null,
                nsfw: entry['nsfw'] == true,
              ),
            );
          }
        }
      }
      return items;
    } on FormatException {
      return const [];
    }
  }

  static String encodeList(List<GameScreenshot> items) =>
      jsonEncode([for (final item in items) item.toJson()]);
}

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
    this.screenshots = const [],
  });

  final String id, name, source, cover, company, summary, released;
  final List<String> aliases;
  final double? rating;
  final bool nsfw;
  final List<GameScreenshot> screenshots;
}
