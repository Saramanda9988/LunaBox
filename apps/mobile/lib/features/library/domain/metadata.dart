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
