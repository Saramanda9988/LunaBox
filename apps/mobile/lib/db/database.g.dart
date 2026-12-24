// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'database.dart';

// ignore_for_file: type=lint
class $GamesTable extends Games with TableInfo<$GamesTable, Game> {
  @override
  final GeneratedDatabase attachedDatabase;
  final String? _alias;
  $GamesTable(this.attachedDatabase, [this._alias]);
  static const VerificationMeta _idMeta = const VerificationMeta('id');
  @override
  late final GeneratedColumn<String> id = GeneratedColumn<String>(
    'id',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _nameMeta = const VerificationMeta('name');
  @override
  late final GeneratedColumn<String> name = GeneratedColumn<String>(
    'name',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _aliasesMeta = const VerificationMeta(
    'aliases',
  );
  @override
  late final GeneratedColumn<String> aliases = GeneratedColumn<String>(
    'aliases',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
    defaultValue: const Constant('[]'),
  );
  static const VerificationMeta _coverUrlMeta = const VerificationMeta(
    'coverUrl',
  );
  @override
  late final GeneratedColumn<String> coverUrl = GeneratedColumn<String>(
    'cover_url',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
    defaultValue: const Constant(''),
  );
  static const VerificationMeta _coverSourceUrlMeta = const VerificationMeta(
    'coverSourceUrl',
  );
  @override
  late final GeneratedColumn<String> coverSourceUrl = GeneratedColumn<String>(
    'cover_source_url',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
    defaultValue: const Constant(''),
  );
  static const VerificationMeta _screenshotsMeta = const VerificationMeta(
    'screenshots',
  );
  @override
  late final GeneratedColumn<String> screenshots = GeneratedColumn<String>(
    'screenshots',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
    defaultValue: const Constant('[]'),
  );
  static const VerificationMeta _companyMeta = const VerificationMeta(
    'company',
  );
  @override
  late final GeneratedColumn<String> company = GeneratedColumn<String>(
    'company',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
    defaultValue: const Constant(''),
  );
  static const VerificationMeta _summaryMeta = const VerificationMeta(
    'summary',
  );
  @override
  late final GeneratedColumn<String> summary = GeneratedColumn<String>(
    'summary',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
    defaultValue: const Constant(''),
  );
  static const VerificationMeta _ratingMeta = const VerificationMeta('rating');
  @override
  late final GeneratedColumn<double> rating = GeneratedColumn<double>(
    'rating',
    aliasedName,
    true,
    type: DriftSqlType.double,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _releaseDateMeta = const VerificationMeta(
    'releaseDate',
  );
  @override
  late final GeneratedColumn<String> releaseDate = GeneratedColumn<String>(
    'release_date',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
    defaultValue: const Constant(''),
  );
  static const VerificationMeta _pathMeta = const VerificationMeta('path');
  @override
  late final GeneratedColumn<String> path = GeneratedColumn<String>(
    'path',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _gameDirectoryMeta = const VerificationMeta(
    'gameDirectory',
  );
  @override
  late final GeneratedColumn<String> gameDirectory = GeneratedColumn<String>(
    'game_directory',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
    defaultConstraints: GeneratedColumn.constraintIsAlways('UNIQUE'),
  );
  static const VerificationMeta _statusMeta = const VerificationMeta('status');
  @override
  late final GeneratedColumn<String> status = GeneratedColumn<String>(
    'status',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
    defaultValue: const Constant('not_started'),
  );
  static const VerificationMeta _sourceTypeMeta = const VerificationMeta(
    'sourceType',
  );
  @override
  late final GeneratedColumn<String> sourceType = GeneratedColumn<String>(
    'source_type',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
    defaultValue: const Constant('local'),
  );
  static const VerificationMeta _sourceIdMeta = const VerificationMeta(
    'sourceId',
  );
  @override
  late final GeneratedColumn<String> sourceId = GeneratedColumn<String>(
    'source_id',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _cachedAtMeta = const VerificationMeta(
    'cachedAt',
  );
  @override
  late final GeneratedColumn<DateTime> cachedAt = GeneratedColumn<DateTime>(
    'cached_at',
    aliasedName,
    true,
    type: DriftSqlType.dateTime,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _createdAtMeta = const VerificationMeta(
    'createdAt',
  );
  @override
  late final GeneratedColumn<DateTime> createdAt = GeneratedColumn<DateTime>(
    'created_at',
    aliasedName,
    false,
    type: DriftSqlType.dateTime,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _updatedAtMeta = const VerificationMeta(
    'updatedAt',
  );
  @override
  late final GeneratedColumn<DateTime> updatedAt = GeneratedColumn<DateTime>(
    'updated_at',
    aliasedName,
    false,
    type: DriftSqlType.dateTime,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _isNsfwMeta = const VerificationMeta('isNsfw');
  @override
  late final GeneratedColumn<bool> isNsfw = GeneratedColumn<bool>(
    'is_nsfw',
    aliasedName,
    false,
    type: DriftSqlType.bool,
    requiredDuringInsert: false,
    defaultConstraints: GeneratedColumn.constraintIsAlways(
      'CHECK ("is_nsfw" IN (0, 1))',
    ),
    defaultValue: const Constant(false),
  );
  static const VerificationMeta _metadataLockedMeta = const VerificationMeta(
    'metadataLocked',
  );
  @override
  late final GeneratedColumn<bool> metadataLocked = GeneratedColumn<bool>(
    'metadata_locked',
    aliasedName,
    false,
    type: DriftSqlType.bool,
    requiredDuringInsert: false,
    defaultConstraints: GeneratedColumn.constraintIsAlways(
      'CHECK ("metadata_locked" IN (0, 1))',
    ),
    defaultValue: const Constant(false),
  );
  @override
  List<GeneratedColumn> get $columns => [
    id,
    name,
    aliases,
    coverUrl,
    coverSourceUrl,
    screenshots,
    company,
    summary,
    rating,
    releaseDate,
    path,
    gameDirectory,
    status,
    sourceType,
    sourceId,
    cachedAt,
    createdAt,
    updatedAt,
    isNsfw,
    metadataLocked,
  ];
  @override
  String get aliasedName => _alias ?? actualTableName;
  @override
  String get actualTableName => $name;
  static const String $name = 'games';
  @override
  VerificationContext validateIntegrity(
    Insertable<Game> instance, {
    bool isInserting = false,
  }) {
    final context = VerificationContext();
    final data = instance.toColumns(true);
    if (data.containsKey('id')) {
      context.handle(_idMeta, id.isAcceptableOrUnknown(data['id']!, _idMeta));
    } else if (isInserting) {
      context.missing(_idMeta);
    }
    if (data.containsKey('name')) {
      context.handle(
        _nameMeta,
        name.isAcceptableOrUnknown(data['name']!, _nameMeta),
      );
    } else if (isInserting) {
      context.missing(_nameMeta);
    }
    if (data.containsKey('aliases')) {
      context.handle(
        _aliasesMeta,
        aliases.isAcceptableOrUnknown(data['aliases']!, _aliasesMeta),
      );
    }
    if (data.containsKey('cover_url')) {
      context.handle(
        _coverUrlMeta,
        coverUrl.isAcceptableOrUnknown(data['cover_url']!, _coverUrlMeta),
      );
    }
    if (data.containsKey('cover_source_url')) {
      context.handle(
        _coverSourceUrlMeta,
        coverSourceUrl.isAcceptableOrUnknown(
          data['cover_source_url']!,
          _coverSourceUrlMeta,
        ),
      );
    }
    if (data.containsKey('screenshots')) {
      context.handle(
        _screenshotsMeta,
        screenshots.isAcceptableOrUnknown(
          data['screenshots']!,
          _screenshotsMeta,
        ),
      );
    }
    if (data.containsKey('company')) {
      context.handle(
        _companyMeta,
        company.isAcceptableOrUnknown(data['company']!, _companyMeta),
      );
    }
    if (data.containsKey('summary')) {
      context.handle(
        _summaryMeta,
        summary.isAcceptableOrUnknown(data['summary']!, _summaryMeta),
      );
    }
    if (data.containsKey('rating')) {
      context.handle(
        _ratingMeta,
        rating.isAcceptableOrUnknown(data['rating']!, _ratingMeta),
      );
    }
    if (data.containsKey('release_date')) {
      context.handle(
        _releaseDateMeta,
        releaseDate.isAcceptableOrUnknown(
          data['release_date']!,
          _releaseDateMeta,
        ),
      );
    }
    if (data.containsKey('path')) {
      context.handle(
        _pathMeta,
        path.isAcceptableOrUnknown(data['path']!, _pathMeta),
      );
    } else if (isInserting) {
      context.missing(_pathMeta);
    }
    if (data.containsKey('game_directory')) {
      context.handle(
        _gameDirectoryMeta,
        gameDirectory.isAcceptableOrUnknown(
          data['game_directory']!,
          _gameDirectoryMeta,
        ),
      );
    } else if (isInserting) {
      context.missing(_gameDirectoryMeta);
    }
    if (data.containsKey('status')) {
      context.handle(
        _statusMeta,
        status.isAcceptableOrUnknown(data['status']!, _statusMeta),
      );
    }
    if (data.containsKey('source_type')) {
      context.handle(
        _sourceTypeMeta,
        sourceType.isAcceptableOrUnknown(data['source_type']!, _sourceTypeMeta),
      );
    }
    if (data.containsKey('source_id')) {
      context.handle(
        _sourceIdMeta,
        sourceId.isAcceptableOrUnknown(data['source_id']!, _sourceIdMeta),
      );
    }
    if (data.containsKey('cached_at')) {
      context.handle(
        _cachedAtMeta,
        cachedAt.isAcceptableOrUnknown(data['cached_at']!, _cachedAtMeta),
      );
    }
    if (data.containsKey('created_at')) {
      context.handle(
        _createdAtMeta,
        createdAt.isAcceptableOrUnknown(data['created_at']!, _createdAtMeta),
      );
    } else if (isInserting) {
      context.missing(_createdAtMeta);
    }
    if (data.containsKey('updated_at')) {
      context.handle(
        _updatedAtMeta,
        updatedAt.isAcceptableOrUnknown(data['updated_at']!, _updatedAtMeta),
      );
    } else if (isInserting) {
      context.missing(_updatedAtMeta);
    }
    if (data.containsKey('is_nsfw')) {
      context.handle(
        _isNsfwMeta,
        isNsfw.isAcceptableOrUnknown(data['is_nsfw']!, _isNsfwMeta),
      );
    }
    if (data.containsKey('metadata_locked')) {
      context.handle(
        _metadataLockedMeta,
        metadataLocked.isAcceptableOrUnknown(
          data['metadata_locked']!,
          _metadataLockedMeta,
        ),
      );
    }
    return context;
  }

  @override
  Set<GeneratedColumn> get $primaryKey => {id};
  @override
  Game map(Map<String, dynamic> data, {String? tablePrefix}) {
    final effectivePrefix = tablePrefix != null ? '$tablePrefix.' : '';
    return Game(
      id: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}id'],
      )!,
      name: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}name'],
      )!,
      aliases: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}aliases'],
      )!,
      coverUrl: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}cover_url'],
      )!,
      coverSourceUrl: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}cover_source_url'],
      )!,
      screenshots: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}screenshots'],
      )!,
      company: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}company'],
      )!,
      summary: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}summary'],
      )!,
      rating: attachedDatabase.typeMapping.read(
        DriftSqlType.double,
        data['${effectivePrefix}rating'],
      ),
      releaseDate: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}release_date'],
      )!,
      path: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}path'],
      )!,
      gameDirectory: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}game_directory'],
      )!,
      status: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}status'],
      )!,
      sourceType: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}source_type'],
      )!,
      sourceId: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}source_id'],
      ),
      cachedAt: attachedDatabase.typeMapping.read(
        DriftSqlType.dateTime,
        data['${effectivePrefix}cached_at'],
      ),
      createdAt: attachedDatabase.typeMapping.read(
        DriftSqlType.dateTime,
        data['${effectivePrefix}created_at'],
      )!,
      updatedAt: attachedDatabase.typeMapping.read(
        DriftSqlType.dateTime,
        data['${effectivePrefix}updated_at'],
      )!,
      isNsfw: attachedDatabase.typeMapping.read(
        DriftSqlType.bool,
        data['${effectivePrefix}is_nsfw'],
      )!,
      metadataLocked: attachedDatabase.typeMapping.read(
        DriftSqlType.bool,
        data['${effectivePrefix}metadata_locked'],
      )!,
    );
  }

  @override
  $GamesTable createAlias(String alias) {
    return $GamesTable(attachedDatabase, alias);
  }
}

class Game extends DataClass implements Insertable<Game> {
  final String id;
  final String name;
  final String aliases;
  final String coverUrl;
  final String coverSourceUrl;
  final String screenshots;
  final String company;
  final String summary;
  final double? rating;
  final String releaseDate;
  final String path;
  final String gameDirectory;
  final String status;
  final String sourceType;
  final String? sourceId;
  final DateTime? cachedAt;
  final DateTime createdAt;
  final DateTime updatedAt;
  final bool isNsfw;
  final bool metadataLocked;
  const Game({
    required this.id,
    required this.name,
    required this.aliases,
    required this.coverUrl,
    required this.coverSourceUrl,
    required this.screenshots,
    required this.company,
    required this.summary,
    this.rating,
    required this.releaseDate,
    required this.path,
    required this.gameDirectory,
    required this.status,
    required this.sourceType,
    this.sourceId,
    this.cachedAt,
    required this.createdAt,
    required this.updatedAt,
    required this.isNsfw,
    required this.metadataLocked,
  });
  @override
  Map<String, Expression> toColumns(bool nullToAbsent) {
    final map = <String, Expression>{};
    map['id'] = Variable<String>(id);
    map['name'] = Variable<String>(name);
    map['aliases'] = Variable<String>(aliases);
    map['cover_url'] = Variable<String>(coverUrl);
    map['cover_source_url'] = Variable<String>(coverSourceUrl);
    map['screenshots'] = Variable<String>(screenshots);
    map['company'] = Variable<String>(company);
    map['summary'] = Variable<String>(summary);
    if (!nullToAbsent || rating != null) {
      map['rating'] = Variable<double>(rating);
    }
    map['release_date'] = Variable<String>(releaseDate);
    map['path'] = Variable<String>(path);
    map['game_directory'] = Variable<String>(gameDirectory);
    map['status'] = Variable<String>(status);
    map['source_type'] = Variable<String>(sourceType);
    if (!nullToAbsent || sourceId != null) {
      map['source_id'] = Variable<String>(sourceId);
    }
    if (!nullToAbsent || cachedAt != null) {
      map['cached_at'] = Variable<DateTime>(cachedAt);
    }
    map['created_at'] = Variable<DateTime>(createdAt);
    map['updated_at'] = Variable<DateTime>(updatedAt);
    map['is_nsfw'] = Variable<bool>(isNsfw);
    map['metadata_locked'] = Variable<bool>(metadataLocked);
    return map;
  }

  GamesCompanion toCompanion(bool nullToAbsent) {
    return GamesCompanion(
      id: Value(id),
      name: Value(name),
      aliases: Value(aliases),
      coverUrl: Value(coverUrl),
      coverSourceUrl: Value(coverSourceUrl),
      screenshots: Value(screenshots),
      company: Value(company),
      summary: Value(summary),
      rating: rating == null && nullToAbsent
          ? const Value.absent()
          : Value(rating),
      releaseDate: Value(releaseDate),
      path: Value(path),
      gameDirectory: Value(gameDirectory),
      status: Value(status),
      sourceType: Value(sourceType),
      sourceId: sourceId == null && nullToAbsent
          ? const Value.absent()
          : Value(sourceId),
      cachedAt: cachedAt == null && nullToAbsent
          ? const Value.absent()
          : Value(cachedAt),
      createdAt: Value(createdAt),
      updatedAt: Value(updatedAt),
      isNsfw: Value(isNsfw),
      metadataLocked: Value(metadataLocked),
    );
  }

  factory Game.fromJson(
    Map<String, dynamic> json, {
    ValueSerializer? serializer,
  }) {
    serializer ??= driftRuntimeOptions.defaultSerializer;
    return Game(
      id: serializer.fromJson<String>(json['id']),
      name: serializer.fromJson<String>(json['name']),
      aliases: serializer.fromJson<String>(json['aliases']),
      coverUrl: serializer.fromJson<String>(json['coverUrl']),
      coverSourceUrl: serializer.fromJson<String>(json['coverSourceUrl']),
      screenshots: serializer.fromJson<String>(json['screenshots']),
      company: serializer.fromJson<String>(json['company']),
      summary: serializer.fromJson<String>(json['summary']),
      rating: serializer.fromJson<double?>(json['rating']),
      releaseDate: serializer.fromJson<String>(json['releaseDate']),
      path: serializer.fromJson<String>(json['path']),
      gameDirectory: serializer.fromJson<String>(json['gameDirectory']),
      status: serializer.fromJson<String>(json['status']),
      sourceType: serializer.fromJson<String>(json['sourceType']),
      sourceId: serializer.fromJson<String?>(json['sourceId']),
      cachedAt: serializer.fromJson<DateTime?>(json['cachedAt']),
      createdAt: serializer.fromJson<DateTime>(json['createdAt']),
      updatedAt: serializer.fromJson<DateTime>(json['updatedAt']),
      isNsfw: serializer.fromJson<bool>(json['isNsfw']),
      metadataLocked: serializer.fromJson<bool>(json['metadataLocked']),
    );
  }
  @override
  Map<String, dynamic> toJson({ValueSerializer? serializer}) {
    serializer ??= driftRuntimeOptions.defaultSerializer;
    return <String, dynamic>{
      'id': serializer.toJson<String>(id),
      'name': serializer.toJson<String>(name),
      'aliases': serializer.toJson<String>(aliases),
      'coverUrl': serializer.toJson<String>(coverUrl),
      'coverSourceUrl': serializer.toJson<String>(coverSourceUrl),
      'screenshots': serializer.toJson<String>(screenshots),
      'company': serializer.toJson<String>(company),
      'summary': serializer.toJson<String>(summary),
      'rating': serializer.toJson<double?>(rating),
      'releaseDate': serializer.toJson<String>(releaseDate),
      'path': serializer.toJson<String>(path),
      'gameDirectory': serializer.toJson<String>(gameDirectory),
      'status': serializer.toJson<String>(status),
      'sourceType': serializer.toJson<String>(sourceType),
      'sourceId': serializer.toJson<String?>(sourceId),
      'cachedAt': serializer.toJson<DateTime?>(cachedAt),
      'createdAt': serializer.toJson<DateTime>(createdAt),
      'updatedAt': serializer.toJson<DateTime>(updatedAt),
      'isNsfw': serializer.toJson<bool>(isNsfw),
      'metadataLocked': serializer.toJson<bool>(metadataLocked),
    };
  }

  Game copyWith({
    String? id,
    String? name,
    String? aliases,
    String? coverUrl,
    String? coverSourceUrl,
    String? screenshots,
    String? company,
    String? summary,
    Value<double?> rating = const Value.absent(),
    String? releaseDate,
    String? path,
    String? gameDirectory,
    String? status,
    String? sourceType,
    Value<String?> sourceId = const Value.absent(),
    Value<DateTime?> cachedAt = const Value.absent(),
    DateTime? createdAt,
    DateTime? updatedAt,
    bool? isNsfw,
    bool? metadataLocked,
  }) => Game(
    id: id ?? this.id,
    name: name ?? this.name,
    aliases: aliases ?? this.aliases,
    coverUrl: coverUrl ?? this.coverUrl,
    coverSourceUrl: coverSourceUrl ?? this.coverSourceUrl,
    screenshots: screenshots ?? this.screenshots,
    company: company ?? this.company,
    summary: summary ?? this.summary,
    rating: rating.present ? rating.value : this.rating,
    releaseDate: releaseDate ?? this.releaseDate,
    path: path ?? this.path,
    gameDirectory: gameDirectory ?? this.gameDirectory,
    status: status ?? this.status,
    sourceType: sourceType ?? this.sourceType,
    sourceId: sourceId.present ? sourceId.value : this.sourceId,
    cachedAt: cachedAt.present ? cachedAt.value : this.cachedAt,
    createdAt: createdAt ?? this.createdAt,
    updatedAt: updatedAt ?? this.updatedAt,
    isNsfw: isNsfw ?? this.isNsfw,
    metadataLocked: metadataLocked ?? this.metadataLocked,
  );
  Game copyWithCompanion(GamesCompanion data) {
    return Game(
      id: data.id.present ? data.id.value : this.id,
      name: data.name.present ? data.name.value : this.name,
      aliases: data.aliases.present ? data.aliases.value : this.aliases,
      coverUrl: data.coverUrl.present ? data.coverUrl.value : this.coverUrl,
      coverSourceUrl: data.coverSourceUrl.present
          ? data.coverSourceUrl.value
          : this.coverSourceUrl,
      screenshots: data.screenshots.present
          ? data.screenshots.value
          : this.screenshots,
      company: data.company.present ? data.company.value : this.company,
      summary: data.summary.present ? data.summary.value : this.summary,
      rating: data.rating.present ? data.rating.value : this.rating,
      releaseDate: data.releaseDate.present
          ? data.releaseDate.value
          : this.releaseDate,
      path: data.path.present ? data.path.value : this.path,
      gameDirectory: data.gameDirectory.present
          ? data.gameDirectory.value
          : this.gameDirectory,
      status: data.status.present ? data.status.value : this.status,
      sourceType: data.sourceType.present
          ? data.sourceType.value
          : this.sourceType,
      sourceId: data.sourceId.present ? data.sourceId.value : this.sourceId,
      cachedAt: data.cachedAt.present ? data.cachedAt.value : this.cachedAt,
      createdAt: data.createdAt.present ? data.createdAt.value : this.createdAt,
      updatedAt: data.updatedAt.present ? data.updatedAt.value : this.updatedAt,
      isNsfw: data.isNsfw.present ? data.isNsfw.value : this.isNsfw,
      metadataLocked: data.metadataLocked.present
          ? data.metadataLocked.value
          : this.metadataLocked,
    );
  }

  @override
  String toString() {
    return (StringBuffer('Game(')
          ..write('id: $id, ')
          ..write('name: $name, ')
          ..write('aliases: $aliases, ')
          ..write('coverUrl: $coverUrl, ')
          ..write('coverSourceUrl: $coverSourceUrl, ')
          ..write('screenshots: $screenshots, ')
          ..write('company: $company, ')
          ..write('summary: $summary, ')
          ..write('rating: $rating, ')
          ..write('releaseDate: $releaseDate, ')
          ..write('path: $path, ')
          ..write('gameDirectory: $gameDirectory, ')
          ..write('status: $status, ')
          ..write('sourceType: $sourceType, ')
          ..write('sourceId: $sourceId, ')
          ..write('cachedAt: $cachedAt, ')
          ..write('createdAt: $createdAt, ')
          ..write('updatedAt: $updatedAt, ')
          ..write('isNsfw: $isNsfw, ')
          ..write('metadataLocked: $metadataLocked')
          ..write(')'))
        .toString();
  }

  @override
  int get hashCode => Object.hash(
    id,
    name,
    aliases,
    coverUrl,
    coverSourceUrl,
    screenshots,
    company,
    summary,
    rating,
    releaseDate,
    path,
    gameDirectory,
    status,
    sourceType,
    sourceId,
    cachedAt,
    createdAt,
    updatedAt,
    isNsfw,
    metadataLocked,
  );
  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      (other is Game &&
          other.id == this.id &&
          other.name == this.name &&
          other.aliases == this.aliases &&
          other.coverUrl == this.coverUrl &&
          other.coverSourceUrl == this.coverSourceUrl &&
          other.screenshots == this.screenshots &&
          other.company == this.company &&
          other.summary == this.summary &&
          other.rating == this.rating &&
          other.releaseDate == this.releaseDate &&
          other.path == this.path &&
          other.gameDirectory == this.gameDirectory &&
          other.status == this.status &&
          other.sourceType == this.sourceType &&
          other.sourceId == this.sourceId &&
          other.cachedAt == this.cachedAt &&
          other.createdAt == this.createdAt &&
          other.updatedAt == this.updatedAt &&
          other.isNsfw == this.isNsfw &&
          other.metadataLocked == this.metadataLocked);
}

class GamesCompanion extends UpdateCompanion<Game> {
  final Value<String> id;
  final Value<String> name;
  final Value<String> aliases;
  final Value<String> coverUrl;
  final Value<String> coverSourceUrl;
  final Value<String> screenshots;
  final Value<String> company;
  final Value<String> summary;
  final Value<double?> rating;
  final Value<String> releaseDate;
  final Value<String> path;
  final Value<String> gameDirectory;
  final Value<String> status;
  final Value<String> sourceType;
  final Value<String?> sourceId;
  final Value<DateTime?> cachedAt;
  final Value<DateTime> createdAt;
  final Value<DateTime> updatedAt;
  final Value<bool> isNsfw;
  final Value<bool> metadataLocked;
  final Value<int> rowid;
  const GamesCompanion({
    this.id = const Value.absent(),
    this.name = const Value.absent(),
    this.aliases = const Value.absent(),
    this.coverUrl = const Value.absent(),
    this.coverSourceUrl = const Value.absent(),
    this.screenshots = const Value.absent(),
    this.company = const Value.absent(),
    this.summary = const Value.absent(),
    this.rating = const Value.absent(),
    this.releaseDate = const Value.absent(),
    this.path = const Value.absent(),
    this.gameDirectory = const Value.absent(),
    this.status = const Value.absent(),
    this.sourceType = const Value.absent(),
    this.sourceId = const Value.absent(),
    this.cachedAt = const Value.absent(),
    this.createdAt = const Value.absent(),
    this.updatedAt = const Value.absent(),
    this.isNsfw = const Value.absent(),
    this.metadataLocked = const Value.absent(),
    this.rowid = const Value.absent(),
  });
  GamesCompanion.insert({
    required String id,
    required String name,
    this.aliases = const Value.absent(),
    this.coverUrl = const Value.absent(),
    this.coverSourceUrl = const Value.absent(),
    this.screenshots = const Value.absent(),
    this.company = const Value.absent(),
    this.summary = const Value.absent(),
    this.rating = const Value.absent(),
    this.releaseDate = const Value.absent(),
    required String path,
    required String gameDirectory,
    this.status = const Value.absent(),
    this.sourceType = const Value.absent(),
    this.sourceId = const Value.absent(),
    this.cachedAt = const Value.absent(),
    required DateTime createdAt,
    required DateTime updatedAt,
    this.isNsfw = const Value.absent(),
    this.metadataLocked = const Value.absent(),
    this.rowid = const Value.absent(),
  }) : id = Value(id),
       name = Value(name),
       path = Value(path),
       gameDirectory = Value(gameDirectory),
       createdAt = Value(createdAt),
       updatedAt = Value(updatedAt);
  static Insertable<Game> custom({
    Expression<String>? id,
    Expression<String>? name,
    Expression<String>? aliases,
    Expression<String>? coverUrl,
    Expression<String>? coverSourceUrl,
    Expression<String>? screenshots,
    Expression<String>? company,
    Expression<String>? summary,
    Expression<double>? rating,
    Expression<String>? releaseDate,
    Expression<String>? path,
    Expression<String>? gameDirectory,
    Expression<String>? status,
    Expression<String>? sourceType,
    Expression<String>? sourceId,
    Expression<DateTime>? cachedAt,
    Expression<DateTime>? createdAt,
    Expression<DateTime>? updatedAt,
    Expression<bool>? isNsfw,
    Expression<bool>? metadataLocked,
    Expression<int>? rowid,
  }) {
    return RawValuesInsertable({
      if (id != null) 'id': id,
      if (name != null) 'name': name,
      if (aliases != null) 'aliases': aliases,
      if (coverUrl != null) 'cover_url': coverUrl,
      if (coverSourceUrl != null) 'cover_source_url': coverSourceUrl,
      if (screenshots != null) 'screenshots': screenshots,
      if (company != null) 'company': company,
      if (summary != null) 'summary': summary,
      if (rating != null) 'rating': rating,
      if (releaseDate != null) 'release_date': releaseDate,
      if (path != null) 'path': path,
      if (gameDirectory != null) 'game_directory': gameDirectory,
      if (status != null) 'status': status,
      if (sourceType != null) 'source_type': sourceType,
      if (sourceId != null) 'source_id': sourceId,
      if (cachedAt != null) 'cached_at': cachedAt,
      if (createdAt != null) 'created_at': createdAt,
      if (updatedAt != null) 'updated_at': updatedAt,
      if (isNsfw != null) 'is_nsfw': isNsfw,
      if (metadataLocked != null) 'metadata_locked': metadataLocked,
      if (rowid != null) 'rowid': rowid,
    });
  }

  GamesCompanion copyWith({
    Value<String>? id,
    Value<String>? name,
    Value<String>? aliases,
    Value<String>? coverUrl,
    Value<String>? coverSourceUrl,
    Value<String>? screenshots,
    Value<String>? company,
    Value<String>? summary,
    Value<double?>? rating,
    Value<String>? releaseDate,
    Value<String>? path,
    Value<String>? gameDirectory,
    Value<String>? status,
    Value<String>? sourceType,
    Value<String?>? sourceId,
    Value<DateTime?>? cachedAt,
    Value<DateTime>? createdAt,
    Value<DateTime>? updatedAt,
    Value<bool>? isNsfw,
    Value<bool>? metadataLocked,
    Value<int>? rowid,
  }) {
    return GamesCompanion(
      id: id ?? this.id,
      name: name ?? this.name,
      aliases: aliases ?? this.aliases,
      coverUrl: coverUrl ?? this.coverUrl,
      coverSourceUrl: coverSourceUrl ?? this.coverSourceUrl,
      screenshots: screenshots ?? this.screenshots,
      company: company ?? this.company,
      summary: summary ?? this.summary,
      rating: rating ?? this.rating,
      releaseDate: releaseDate ?? this.releaseDate,
      path: path ?? this.path,
      gameDirectory: gameDirectory ?? this.gameDirectory,
      status: status ?? this.status,
      sourceType: sourceType ?? this.sourceType,
      sourceId: sourceId ?? this.sourceId,
      cachedAt: cachedAt ?? this.cachedAt,
      createdAt: createdAt ?? this.createdAt,
      updatedAt: updatedAt ?? this.updatedAt,
      isNsfw: isNsfw ?? this.isNsfw,
      metadataLocked: metadataLocked ?? this.metadataLocked,
      rowid: rowid ?? this.rowid,
    );
  }

  @override
  Map<String, Expression> toColumns(bool nullToAbsent) {
    final map = <String, Expression>{};
    if (id.present) {
      map['id'] = Variable<String>(id.value);
    }
    if (name.present) {
      map['name'] = Variable<String>(name.value);
    }
    if (aliases.present) {
      map['aliases'] = Variable<String>(aliases.value);
    }
    if (coverUrl.present) {
      map['cover_url'] = Variable<String>(coverUrl.value);
    }
    if (coverSourceUrl.present) {
      map['cover_source_url'] = Variable<String>(coverSourceUrl.value);
    }
    if (screenshots.present) {
      map['screenshots'] = Variable<String>(screenshots.value);
    }
    if (company.present) {
      map['company'] = Variable<String>(company.value);
    }
    if (summary.present) {
      map['summary'] = Variable<String>(summary.value);
    }
    if (rating.present) {
      map['rating'] = Variable<double>(rating.value);
    }
    if (releaseDate.present) {
      map['release_date'] = Variable<String>(releaseDate.value);
    }
    if (path.present) {
      map['path'] = Variable<String>(path.value);
    }
    if (gameDirectory.present) {
      map['game_directory'] = Variable<String>(gameDirectory.value);
    }
    if (status.present) {
      map['status'] = Variable<String>(status.value);
    }
    if (sourceType.present) {
      map['source_type'] = Variable<String>(sourceType.value);
    }
    if (sourceId.present) {
      map['source_id'] = Variable<String>(sourceId.value);
    }
    if (cachedAt.present) {
      map['cached_at'] = Variable<DateTime>(cachedAt.value);
    }
    if (createdAt.present) {
      map['created_at'] = Variable<DateTime>(createdAt.value);
    }
    if (updatedAt.present) {
      map['updated_at'] = Variable<DateTime>(updatedAt.value);
    }
    if (isNsfw.present) {
      map['is_nsfw'] = Variable<bool>(isNsfw.value);
    }
    if (metadataLocked.present) {
      map['metadata_locked'] = Variable<bool>(metadataLocked.value);
    }
    if (rowid.present) {
      map['rowid'] = Variable<int>(rowid.value);
    }
    return map;
  }

  @override
  String toString() {
    return (StringBuffer('GamesCompanion(')
          ..write('id: $id, ')
          ..write('name: $name, ')
          ..write('aliases: $aliases, ')
          ..write('coverUrl: $coverUrl, ')
          ..write('coverSourceUrl: $coverSourceUrl, ')
          ..write('screenshots: $screenshots, ')
          ..write('company: $company, ')
          ..write('summary: $summary, ')
          ..write('rating: $rating, ')
          ..write('releaseDate: $releaseDate, ')
          ..write('path: $path, ')
          ..write('gameDirectory: $gameDirectory, ')
          ..write('status: $status, ')
          ..write('sourceType: $sourceType, ')
          ..write('sourceId: $sourceId, ')
          ..write('cachedAt: $cachedAt, ')
          ..write('createdAt: $createdAt, ')
          ..write('updatedAt: $updatedAt, ')
          ..write('isNsfw: $isNsfw, ')
          ..write('metadataLocked: $metadataLocked, ')
          ..write('rowid: $rowid')
          ..write(')'))
        .toString();
  }
}

class $PlaySessionsTable extends PlaySessions
    with TableInfo<$PlaySessionsTable, PlaySession> {
  @override
  final GeneratedDatabase attachedDatabase;
  final String? _alias;
  $PlaySessionsTable(this.attachedDatabase, [this._alias]);
  static const VerificationMeta _idMeta = const VerificationMeta('id');
  @override
  late final GeneratedColumn<String> id = GeneratedColumn<String>(
    'id',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _gameIdMeta = const VerificationMeta('gameId');
  @override
  late final GeneratedColumn<String> gameId = GeneratedColumn<String>(
    'game_id',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
    defaultConstraints: GeneratedColumn.constraintIsAlways(
      'REFERENCES games (id) ON DELETE CASCADE',
    ),
  );
  static const VerificationMeta _startTimeMeta = const VerificationMeta(
    'startTime',
  );
  @override
  late final GeneratedColumn<DateTime> startTime = GeneratedColumn<DateTime>(
    'start_time',
    aliasedName,
    false,
    type: DriftSqlType.dateTime,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _endTimeMeta = const VerificationMeta(
    'endTime',
  );
  @override
  late final GeneratedColumn<DateTime> endTime = GeneratedColumn<DateTime>(
    'end_time',
    aliasedName,
    true,
    type: DriftSqlType.dateTime,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _durationMeta = const VerificationMeta(
    'duration',
  );
  @override
  late final GeneratedColumn<int> duration = GeneratedColumn<int>(
    'duration',
    aliasedName,
    true,
    type: DriftSqlType.int,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _updatedAtMeta = const VerificationMeta(
    'updatedAt',
  );
  @override
  late final GeneratedColumn<DateTime> updatedAt = GeneratedColumn<DateTime>(
    'updated_at',
    aliasedName,
    false,
    type: DriftSqlType.dateTime,
    requiredDuringInsert: true,
  );
  @override
  List<GeneratedColumn> get $columns => [
    id,
    gameId,
    startTime,
    endTime,
    duration,
    updatedAt,
  ];
  @override
  String get aliasedName => _alias ?? actualTableName;
  @override
  String get actualTableName => $name;
  static const String $name = 'play_sessions';
  @override
  VerificationContext validateIntegrity(
    Insertable<PlaySession> instance, {
    bool isInserting = false,
  }) {
    final context = VerificationContext();
    final data = instance.toColumns(true);
    if (data.containsKey('id')) {
      context.handle(_idMeta, id.isAcceptableOrUnknown(data['id']!, _idMeta));
    } else if (isInserting) {
      context.missing(_idMeta);
    }
    if (data.containsKey('game_id')) {
      context.handle(
        _gameIdMeta,
        gameId.isAcceptableOrUnknown(data['game_id']!, _gameIdMeta),
      );
    } else if (isInserting) {
      context.missing(_gameIdMeta);
    }
    if (data.containsKey('start_time')) {
      context.handle(
        _startTimeMeta,
        startTime.isAcceptableOrUnknown(data['start_time']!, _startTimeMeta),
      );
    } else if (isInserting) {
      context.missing(_startTimeMeta);
    }
    if (data.containsKey('end_time')) {
      context.handle(
        _endTimeMeta,
        endTime.isAcceptableOrUnknown(data['end_time']!, _endTimeMeta),
      );
    }
    if (data.containsKey('duration')) {
      context.handle(
        _durationMeta,
        duration.isAcceptableOrUnknown(data['duration']!, _durationMeta),
      );
    }
    if (data.containsKey('updated_at')) {
      context.handle(
        _updatedAtMeta,
        updatedAt.isAcceptableOrUnknown(data['updated_at']!, _updatedAtMeta),
      );
    } else if (isInserting) {
      context.missing(_updatedAtMeta);
    }
    return context;
  }

  @override
  Set<GeneratedColumn> get $primaryKey => {id};
  @override
  PlaySession map(Map<String, dynamic> data, {String? tablePrefix}) {
    final effectivePrefix = tablePrefix != null ? '$tablePrefix.' : '';
    return PlaySession(
      id: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}id'],
      )!,
      gameId: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}game_id'],
      )!,
      startTime: attachedDatabase.typeMapping.read(
        DriftSqlType.dateTime,
        data['${effectivePrefix}start_time'],
      )!,
      endTime: attachedDatabase.typeMapping.read(
        DriftSqlType.dateTime,
        data['${effectivePrefix}end_time'],
      ),
      duration: attachedDatabase.typeMapping.read(
        DriftSqlType.int,
        data['${effectivePrefix}duration'],
      ),
      updatedAt: attachedDatabase.typeMapping.read(
        DriftSqlType.dateTime,
        data['${effectivePrefix}updated_at'],
      )!,
    );
  }

  @override
  $PlaySessionsTable createAlias(String alias) {
    return $PlaySessionsTable(attachedDatabase, alias);
  }
}

class PlaySession extends DataClass implements Insertable<PlaySession> {
  final String id;
  final String gameId;
  final DateTime startTime;
  final DateTime? endTime;
  final int? duration;
  final DateTime updatedAt;
  const PlaySession({
    required this.id,
    required this.gameId,
    required this.startTime,
    this.endTime,
    this.duration,
    required this.updatedAt,
  });
  @override
  Map<String, Expression> toColumns(bool nullToAbsent) {
    final map = <String, Expression>{};
    map['id'] = Variable<String>(id);
    map['game_id'] = Variable<String>(gameId);
    map['start_time'] = Variable<DateTime>(startTime);
    if (!nullToAbsent || endTime != null) {
      map['end_time'] = Variable<DateTime>(endTime);
    }
    if (!nullToAbsent || duration != null) {
      map['duration'] = Variable<int>(duration);
    }
    map['updated_at'] = Variable<DateTime>(updatedAt);
    return map;
  }

  PlaySessionsCompanion toCompanion(bool nullToAbsent) {
    return PlaySessionsCompanion(
      id: Value(id),
      gameId: Value(gameId),
      startTime: Value(startTime),
      endTime: endTime == null && nullToAbsent
          ? const Value.absent()
          : Value(endTime),
      duration: duration == null && nullToAbsent
          ? const Value.absent()
          : Value(duration),
      updatedAt: Value(updatedAt),
    );
  }

  factory PlaySession.fromJson(
    Map<String, dynamic> json, {
    ValueSerializer? serializer,
  }) {
    serializer ??= driftRuntimeOptions.defaultSerializer;
    return PlaySession(
      id: serializer.fromJson<String>(json['id']),
      gameId: serializer.fromJson<String>(json['gameId']),
      startTime: serializer.fromJson<DateTime>(json['startTime']),
      endTime: serializer.fromJson<DateTime?>(json['endTime']),
      duration: serializer.fromJson<int?>(json['duration']),
      updatedAt: serializer.fromJson<DateTime>(json['updatedAt']),
    );
  }
  @override
  Map<String, dynamic> toJson({ValueSerializer? serializer}) {
    serializer ??= driftRuntimeOptions.defaultSerializer;
    return <String, dynamic>{
      'id': serializer.toJson<String>(id),
      'gameId': serializer.toJson<String>(gameId),
      'startTime': serializer.toJson<DateTime>(startTime),
      'endTime': serializer.toJson<DateTime?>(endTime),
      'duration': serializer.toJson<int?>(duration),
      'updatedAt': serializer.toJson<DateTime>(updatedAt),
    };
  }

  PlaySession copyWith({
    String? id,
    String? gameId,
    DateTime? startTime,
    Value<DateTime?> endTime = const Value.absent(),
    Value<int?> duration = const Value.absent(),
    DateTime? updatedAt,
  }) => PlaySession(
    id: id ?? this.id,
    gameId: gameId ?? this.gameId,
    startTime: startTime ?? this.startTime,
    endTime: endTime.present ? endTime.value : this.endTime,
    duration: duration.present ? duration.value : this.duration,
    updatedAt: updatedAt ?? this.updatedAt,
  );
  PlaySession copyWithCompanion(PlaySessionsCompanion data) {
    return PlaySession(
      id: data.id.present ? data.id.value : this.id,
      gameId: data.gameId.present ? data.gameId.value : this.gameId,
      startTime: data.startTime.present ? data.startTime.value : this.startTime,
      endTime: data.endTime.present ? data.endTime.value : this.endTime,
      duration: data.duration.present ? data.duration.value : this.duration,
      updatedAt: data.updatedAt.present ? data.updatedAt.value : this.updatedAt,
    );
  }

  @override
  String toString() {
    return (StringBuffer('PlaySession(')
          ..write('id: $id, ')
          ..write('gameId: $gameId, ')
          ..write('startTime: $startTime, ')
          ..write('endTime: $endTime, ')
          ..write('duration: $duration, ')
          ..write('updatedAt: $updatedAt')
          ..write(')'))
        .toString();
  }

  @override
  int get hashCode =>
      Object.hash(id, gameId, startTime, endTime, duration, updatedAt);
  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      (other is PlaySession &&
          other.id == this.id &&
          other.gameId == this.gameId &&
          other.startTime == this.startTime &&
          other.endTime == this.endTime &&
          other.duration == this.duration &&
          other.updatedAt == this.updatedAt);
}

class PlaySessionsCompanion extends UpdateCompanion<PlaySession> {
  final Value<String> id;
  final Value<String> gameId;
  final Value<DateTime> startTime;
  final Value<DateTime?> endTime;
  final Value<int?> duration;
  final Value<DateTime> updatedAt;
  final Value<int> rowid;
  const PlaySessionsCompanion({
    this.id = const Value.absent(),
    this.gameId = const Value.absent(),
    this.startTime = const Value.absent(),
    this.endTime = const Value.absent(),
    this.duration = const Value.absent(),
    this.updatedAt = const Value.absent(),
    this.rowid = const Value.absent(),
  });
  PlaySessionsCompanion.insert({
    required String id,
    required String gameId,
    required DateTime startTime,
    this.endTime = const Value.absent(),
    this.duration = const Value.absent(),
    required DateTime updatedAt,
    this.rowid = const Value.absent(),
  }) : id = Value(id),
       gameId = Value(gameId),
       startTime = Value(startTime),
       updatedAt = Value(updatedAt);
  static Insertable<PlaySession> custom({
    Expression<String>? id,
    Expression<String>? gameId,
    Expression<DateTime>? startTime,
    Expression<DateTime>? endTime,
    Expression<int>? duration,
    Expression<DateTime>? updatedAt,
    Expression<int>? rowid,
  }) {
    return RawValuesInsertable({
      if (id != null) 'id': id,
      if (gameId != null) 'game_id': gameId,
      if (startTime != null) 'start_time': startTime,
      if (endTime != null) 'end_time': endTime,
      if (duration != null) 'duration': duration,
      if (updatedAt != null) 'updated_at': updatedAt,
      if (rowid != null) 'rowid': rowid,
    });
  }

  PlaySessionsCompanion copyWith({
    Value<String>? id,
    Value<String>? gameId,
    Value<DateTime>? startTime,
    Value<DateTime?>? endTime,
    Value<int?>? duration,
    Value<DateTime>? updatedAt,
    Value<int>? rowid,
  }) {
    return PlaySessionsCompanion(
      id: id ?? this.id,
      gameId: gameId ?? this.gameId,
      startTime: startTime ?? this.startTime,
      endTime: endTime ?? this.endTime,
      duration: duration ?? this.duration,
      updatedAt: updatedAt ?? this.updatedAt,
      rowid: rowid ?? this.rowid,
    );
  }

  @override
  Map<String, Expression> toColumns(bool nullToAbsent) {
    final map = <String, Expression>{};
    if (id.present) {
      map['id'] = Variable<String>(id.value);
    }
    if (gameId.present) {
      map['game_id'] = Variable<String>(gameId.value);
    }
    if (startTime.present) {
      map['start_time'] = Variable<DateTime>(startTime.value);
    }
    if (endTime.present) {
      map['end_time'] = Variable<DateTime>(endTime.value);
    }
    if (duration.present) {
      map['duration'] = Variable<int>(duration.value);
    }
    if (updatedAt.present) {
      map['updated_at'] = Variable<DateTime>(updatedAt.value);
    }
    if (rowid.present) {
      map['rowid'] = Variable<int>(rowid.value);
    }
    return map;
  }

  @override
  String toString() {
    return (StringBuffer('PlaySessionsCompanion(')
          ..write('id: $id, ')
          ..write('gameId: $gameId, ')
          ..write('startTime: $startTime, ')
          ..write('endTime: $endTime, ')
          ..write('duration: $duration, ')
          ..write('updatedAt: $updatedAt, ')
          ..write('rowid: $rowid')
          ..write(')'))
        .toString();
  }
}

class $GameMetadataSourcesTable extends GameMetadataSources
    with TableInfo<$GameMetadataSourcesTable, GameMetadataSource> {
  @override
  final GeneratedDatabase attachedDatabase;
  final String? _alias;
  $GameMetadataSourcesTable(this.attachedDatabase, [this._alias]);
  static const VerificationMeta _gameIdMeta = const VerificationMeta('gameId');
  @override
  late final GeneratedColumn<String> gameId = GeneratedColumn<String>(
    'game_id',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
    defaultConstraints: GeneratedColumn.constraintIsAlways(
      'REFERENCES games (id) ON DELETE CASCADE',
    ),
  );
  static const VerificationMeta _sourceTypeMeta = const VerificationMeta(
    'sourceType',
  );
  @override
  late final GeneratedColumn<String> sourceType = GeneratedColumn<String>(
    'source_type',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _sourceIdMeta = const VerificationMeta(
    'sourceId',
  );
  @override
  late final GeneratedColumn<String> sourceId = GeneratedColumn<String>(
    'source_id',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _cachedAtMeta = const VerificationMeta(
    'cachedAt',
  );
  @override
  late final GeneratedColumn<DateTime> cachedAt = GeneratedColumn<DateTime>(
    'cached_at',
    aliasedName,
    false,
    type: DriftSqlType.dateTime,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _createdAtMeta = const VerificationMeta(
    'createdAt',
  );
  @override
  late final GeneratedColumn<DateTime> createdAt = GeneratedColumn<DateTime>(
    'created_at',
    aliasedName,
    false,
    type: DriftSqlType.dateTime,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _updatedAtMeta = const VerificationMeta(
    'updatedAt',
  );
  @override
  late final GeneratedColumn<DateTime> updatedAt = GeneratedColumn<DateTime>(
    'updated_at',
    aliasedName,
    false,
    type: DriftSqlType.dateTime,
    requiredDuringInsert: true,
  );
  @override
  List<GeneratedColumn> get $columns => [
    gameId,
    sourceType,
    sourceId,
    cachedAt,
    createdAt,
    updatedAt,
  ];
  @override
  String get aliasedName => _alias ?? actualTableName;
  @override
  String get actualTableName => $name;
  static const String $name = 'game_metadata_sources';
  @override
  VerificationContext validateIntegrity(
    Insertable<GameMetadataSource> instance, {
    bool isInserting = false,
  }) {
    final context = VerificationContext();
    final data = instance.toColumns(true);
    if (data.containsKey('game_id')) {
      context.handle(
        _gameIdMeta,
        gameId.isAcceptableOrUnknown(data['game_id']!, _gameIdMeta),
      );
    } else if (isInserting) {
      context.missing(_gameIdMeta);
    }
    if (data.containsKey('source_type')) {
      context.handle(
        _sourceTypeMeta,
        sourceType.isAcceptableOrUnknown(data['source_type']!, _sourceTypeMeta),
      );
    } else if (isInserting) {
      context.missing(_sourceTypeMeta);
    }
    if (data.containsKey('source_id')) {
      context.handle(
        _sourceIdMeta,
        sourceId.isAcceptableOrUnknown(data['source_id']!, _sourceIdMeta),
      );
    } else if (isInserting) {
      context.missing(_sourceIdMeta);
    }
    if (data.containsKey('cached_at')) {
      context.handle(
        _cachedAtMeta,
        cachedAt.isAcceptableOrUnknown(data['cached_at']!, _cachedAtMeta),
      );
    } else if (isInserting) {
      context.missing(_cachedAtMeta);
    }
    if (data.containsKey('created_at')) {
      context.handle(
        _createdAtMeta,
        createdAt.isAcceptableOrUnknown(data['created_at']!, _createdAtMeta),
      );
    } else if (isInserting) {
      context.missing(_createdAtMeta);
    }
    if (data.containsKey('updated_at')) {
      context.handle(
        _updatedAtMeta,
        updatedAt.isAcceptableOrUnknown(data['updated_at']!, _updatedAtMeta),
      );
    } else if (isInserting) {
      context.missing(_updatedAtMeta);
    }
    return context;
  }

  @override
  Set<GeneratedColumn> get $primaryKey => {gameId, sourceType};
  @override
  GameMetadataSource map(Map<String, dynamic> data, {String? tablePrefix}) {
    final effectivePrefix = tablePrefix != null ? '$tablePrefix.' : '';
    return GameMetadataSource(
      gameId: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}game_id'],
      )!,
      sourceType: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}source_type'],
      )!,
      sourceId: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}source_id'],
      )!,
      cachedAt: attachedDatabase.typeMapping.read(
        DriftSqlType.dateTime,
        data['${effectivePrefix}cached_at'],
      )!,
      createdAt: attachedDatabase.typeMapping.read(
        DriftSqlType.dateTime,
        data['${effectivePrefix}created_at'],
      )!,
      updatedAt: attachedDatabase.typeMapping.read(
        DriftSqlType.dateTime,
        data['${effectivePrefix}updated_at'],
      )!,
    );
  }

  @override
  $GameMetadataSourcesTable createAlias(String alias) {
    return $GameMetadataSourcesTable(attachedDatabase, alias);
  }
}

class GameMetadataSource extends DataClass
    implements Insertable<GameMetadataSource> {
  final String gameId;
  final String sourceType;
  final String sourceId;
  final DateTime cachedAt;
  final DateTime createdAt;
  final DateTime updatedAt;
  const GameMetadataSource({
    required this.gameId,
    required this.sourceType,
    required this.sourceId,
    required this.cachedAt,
    required this.createdAt,
    required this.updatedAt,
  });
  @override
  Map<String, Expression> toColumns(bool nullToAbsent) {
    final map = <String, Expression>{};
    map['game_id'] = Variable<String>(gameId);
    map['source_type'] = Variable<String>(sourceType);
    map['source_id'] = Variable<String>(sourceId);
    map['cached_at'] = Variable<DateTime>(cachedAt);
    map['created_at'] = Variable<DateTime>(createdAt);
    map['updated_at'] = Variable<DateTime>(updatedAt);
    return map;
  }

  GameMetadataSourcesCompanion toCompanion(bool nullToAbsent) {
    return GameMetadataSourcesCompanion(
      gameId: Value(gameId),
      sourceType: Value(sourceType),
      sourceId: Value(sourceId),
      cachedAt: Value(cachedAt),
      createdAt: Value(createdAt),
      updatedAt: Value(updatedAt),
    );
  }

  factory GameMetadataSource.fromJson(
    Map<String, dynamic> json, {
    ValueSerializer? serializer,
  }) {
    serializer ??= driftRuntimeOptions.defaultSerializer;
    return GameMetadataSource(
      gameId: serializer.fromJson<String>(json['gameId']),
      sourceType: serializer.fromJson<String>(json['sourceType']),
      sourceId: serializer.fromJson<String>(json['sourceId']),
      cachedAt: serializer.fromJson<DateTime>(json['cachedAt']),
      createdAt: serializer.fromJson<DateTime>(json['createdAt']),
      updatedAt: serializer.fromJson<DateTime>(json['updatedAt']),
    );
  }
  @override
  Map<String, dynamic> toJson({ValueSerializer? serializer}) {
    serializer ??= driftRuntimeOptions.defaultSerializer;
    return <String, dynamic>{
      'gameId': serializer.toJson<String>(gameId),
      'sourceType': serializer.toJson<String>(sourceType),
      'sourceId': serializer.toJson<String>(sourceId),
      'cachedAt': serializer.toJson<DateTime>(cachedAt),
      'createdAt': serializer.toJson<DateTime>(createdAt),
      'updatedAt': serializer.toJson<DateTime>(updatedAt),
    };
  }

  GameMetadataSource copyWith({
    String? gameId,
    String? sourceType,
    String? sourceId,
    DateTime? cachedAt,
    DateTime? createdAt,
    DateTime? updatedAt,
  }) => GameMetadataSource(
    gameId: gameId ?? this.gameId,
    sourceType: sourceType ?? this.sourceType,
    sourceId: sourceId ?? this.sourceId,
    cachedAt: cachedAt ?? this.cachedAt,
    createdAt: createdAt ?? this.createdAt,
    updatedAt: updatedAt ?? this.updatedAt,
  );
  GameMetadataSource copyWithCompanion(GameMetadataSourcesCompanion data) {
    return GameMetadataSource(
      gameId: data.gameId.present ? data.gameId.value : this.gameId,
      sourceType: data.sourceType.present
          ? data.sourceType.value
          : this.sourceType,
      sourceId: data.sourceId.present ? data.sourceId.value : this.sourceId,
      cachedAt: data.cachedAt.present ? data.cachedAt.value : this.cachedAt,
      createdAt: data.createdAt.present ? data.createdAt.value : this.createdAt,
      updatedAt: data.updatedAt.present ? data.updatedAt.value : this.updatedAt,
    );
  }

  @override
  String toString() {
    return (StringBuffer('GameMetadataSource(')
          ..write('gameId: $gameId, ')
          ..write('sourceType: $sourceType, ')
          ..write('sourceId: $sourceId, ')
          ..write('cachedAt: $cachedAt, ')
          ..write('createdAt: $createdAt, ')
          ..write('updatedAt: $updatedAt')
          ..write(')'))
        .toString();
  }

  @override
  int get hashCode =>
      Object.hash(gameId, sourceType, sourceId, cachedAt, createdAt, updatedAt);
  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      (other is GameMetadataSource &&
          other.gameId == this.gameId &&
          other.sourceType == this.sourceType &&
          other.sourceId == this.sourceId &&
          other.cachedAt == this.cachedAt &&
          other.createdAt == this.createdAt &&
          other.updatedAt == this.updatedAt);
}

class GameMetadataSourcesCompanion extends UpdateCompanion<GameMetadataSource> {
  final Value<String> gameId;
  final Value<String> sourceType;
  final Value<String> sourceId;
  final Value<DateTime> cachedAt;
  final Value<DateTime> createdAt;
  final Value<DateTime> updatedAt;
  final Value<int> rowid;
  const GameMetadataSourcesCompanion({
    this.gameId = const Value.absent(),
    this.sourceType = const Value.absent(),
    this.sourceId = const Value.absent(),
    this.cachedAt = const Value.absent(),
    this.createdAt = const Value.absent(),
    this.updatedAt = const Value.absent(),
    this.rowid = const Value.absent(),
  });
  GameMetadataSourcesCompanion.insert({
    required String gameId,
    required String sourceType,
    required String sourceId,
    required DateTime cachedAt,
    required DateTime createdAt,
    required DateTime updatedAt,
    this.rowid = const Value.absent(),
  }) : gameId = Value(gameId),
       sourceType = Value(sourceType),
       sourceId = Value(sourceId),
       cachedAt = Value(cachedAt),
       createdAt = Value(createdAt),
       updatedAt = Value(updatedAt);
  static Insertable<GameMetadataSource> custom({
    Expression<String>? gameId,
    Expression<String>? sourceType,
    Expression<String>? sourceId,
    Expression<DateTime>? cachedAt,
    Expression<DateTime>? createdAt,
    Expression<DateTime>? updatedAt,
    Expression<int>? rowid,
  }) {
    return RawValuesInsertable({
      if (gameId != null) 'game_id': gameId,
      if (sourceType != null) 'source_type': sourceType,
      if (sourceId != null) 'source_id': sourceId,
      if (cachedAt != null) 'cached_at': cachedAt,
      if (createdAt != null) 'created_at': createdAt,
      if (updatedAt != null) 'updated_at': updatedAt,
      if (rowid != null) 'rowid': rowid,
    });
  }

  GameMetadataSourcesCompanion copyWith({
    Value<String>? gameId,
    Value<String>? sourceType,
    Value<String>? sourceId,
    Value<DateTime>? cachedAt,
    Value<DateTime>? createdAt,
    Value<DateTime>? updatedAt,
    Value<int>? rowid,
  }) {
    return GameMetadataSourcesCompanion(
      gameId: gameId ?? this.gameId,
      sourceType: sourceType ?? this.sourceType,
      sourceId: sourceId ?? this.sourceId,
      cachedAt: cachedAt ?? this.cachedAt,
      createdAt: createdAt ?? this.createdAt,
      updatedAt: updatedAt ?? this.updatedAt,
      rowid: rowid ?? this.rowid,
    );
  }

  @override
  Map<String, Expression> toColumns(bool nullToAbsent) {
    final map = <String, Expression>{};
    if (gameId.present) {
      map['game_id'] = Variable<String>(gameId.value);
    }
    if (sourceType.present) {
      map['source_type'] = Variable<String>(sourceType.value);
    }
    if (sourceId.present) {
      map['source_id'] = Variable<String>(sourceId.value);
    }
    if (cachedAt.present) {
      map['cached_at'] = Variable<DateTime>(cachedAt.value);
    }
    if (createdAt.present) {
      map['created_at'] = Variable<DateTime>(createdAt.value);
    }
    if (updatedAt.present) {
      map['updated_at'] = Variable<DateTime>(updatedAt.value);
    }
    if (rowid.present) {
      map['rowid'] = Variable<int>(rowid.value);
    }
    return map;
  }

  @override
  String toString() {
    return (StringBuffer('GameMetadataSourcesCompanion(')
          ..write('gameId: $gameId, ')
          ..write('sourceType: $sourceType, ')
          ..write('sourceId: $sourceId, ')
          ..write('cachedAt: $cachedAt, ')
          ..write('createdAt: $createdAt, ')
          ..write('updatedAt: $updatedAt, ')
          ..write('rowid: $rowid')
          ..write(')'))
        .toString();
  }
}

class $GameLaunchProfilesTable extends GameLaunchProfiles
    with TableInfo<$GameLaunchProfilesTable, GameLaunchProfile> {
  @override
  final GeneratedDatabase attachedDatabase;
  final String? _alias;
  $GameLaunchProfilesTable(this.attachedDatabase, [this._alias]);
  static const VerificationMeta _gameIdMeta = const VerificationMeta('gameId');
  @override
  late final GeneratedColumn<String> gameId = GeneratedColumn<String>(
    'game_id',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
    defaultConstraints: GeneratedColumn.constraintIsAlways(
      'REFERENCES games (id) ON DELETE CASCADE',
    ),
  );
  static const VerificationMeta _launcherMeta = const VerificationMeta(
    'launcher',
  );
  @override
  late final GeneratedColumn<String> launcher = GeneratedColumn<String>(
    'launcher',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
    defaultValue: const Constant('umeshu'),
  );
  static const VerificationMeta _factsJsonMeta = const VerificationMeta(
    'factsJson',
  );
  @override
  late final GeneratedColumn<String> factsJson = GeneratedColumn<String>(
    'facts_json',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _settingsJsonMeta = const VerificationMeta(
    'settingsJson',
  );
  @override
  late final GeneratedColumn<String> settingsJson = GeneratedColumn<String>(
    'settings_json',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _prefixIdMeta = const VerificationMeta(
    'prefixId',
  );
  @override
  late final GeneratedColumn<String> prefixId = GeneratedColumn<String>(
    'prefix_id',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _updatedAtMeta = const VerificationMeta(
    'updatedAt',
  );
  @override
  late final GeneratedColumn<DateTime> updatedAt = GeneratedColumn<DateTime>(
    'updated_at',
    aliasedName,
    false,
    type: DriftSqlType.dateTime,
    requiredDuringInsert: true,
  );
  @override
  List<GeneratedColumn> get $columns => [
    gameId,
    launcher,
    factsJson,
    settingsJson,
    prefixId,
    updatedAt,
  ];
  @override
  String get aliasedName => _alias ?? actualTableName;
  @override
  String get actualTableName => $name;
  static const String $name = 'game_launch_profiles';
  @override
  VerificationContext validateIntegrity(
    Insertable<GameLaunchProfile> instance, {
    bool isInserting = false,
  }) {
    final context = VerificationContext();
    final data = instance.toColumns(true);
    if (data.containsKey('game_id')) {
      context.handle(
        _gameIdMeta,
        gameId.isAcceptableOrUnknown(data['game_id']!, _gameIdMeta),
      );
    } else if (isInserting) {
      context.missing(_gameIdMeta);
    }
    if (data.containsKey('launcher')) {
      context.handle(
        _launcherMeta,
        launcher.isAcceptableOrUnknown(data['launcher']!, _launcherMeta),
      );
    }
    if (data.containsKey('facts_json')) {
      context.handle(
        _factsJsonMeta,
        factsJson.isAcceptableOrUnknown(data['facts_json']!, _factsJsonMeta),
      );
    }
    if (data.containsKey('settings_json')) {
      context.handle(
        _settingsJsonMeta,
        settingsJson.isAcceptableOrUnknown(
          data['settings_json']!,
          _settingsJsonMeta,
        ),
      );
    }
    if (data.containsKey('prefix_id')) {
      context.handle(
        _prefixIdMeta,
        prefixId.isAcceptableOrUnknown(data['prefix_id']!, _prefixIdMeta),
      );
    } else if (isInserting) {
      context.missing(_prefixIdMeta);
    }
    if (data.containsKey('updated_at')) {
      context.handle(
        _updatedAtMeta,
        updatedAt.isAcceptableOrUnknown(data['updated_at']!, _updatedAtMeta),
      );
    } else if (isInserting) {
      context.missing(_updatedAtMeta);
    }
    return context;
  }

  @override
  Set<GeneratedColumn> get $primaryKey => {gameId};
  @override
  GameLaunchProfile map(Map<String, dynamic> data, {String? tablePrefix}) {
    final effectivePrefix = tablePrefix != null ? '$tablePrefix.' : '';
    return GameLaunchProfile(
      gameId: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}game_id'],
      )!,
      launcher: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}launcher'],
      )!,
      factsJson: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}facts_json'],
      ),
      settingsJson: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}settings_json'],
      ),
      prefixId: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}prefix_id'],
      )!,
      updatedAt: attachedDatabase.typeMapping.read(
        DriftSqlType.dateTime,
        data['${effectivePrefix}updated_at'],
      )!,
    );
  }

  @override
  $GameLaunchProfilesTable createAlias(String alias) {
    return $GameLaunchProfilesTable(attachedDatabase, alias);
  }
}

class GameLaunchProfile extends DataClass
    implements Insertable<GameLaunchProfile> {
  final String gameId;
  final String launcher;
  final String? factsJson;
  final String? settingsJson;
  final String prefixId;
  final DateTime updatedAt;
  const GameLaunchProfile({
    required this.gameId,
    required this.launcher,
    this.factsJson,
    this.settingsJson,
    required this.prefixId,
    required this.updatedAt,
  });
  @override
  Map<String, Expression> toColumns(bool nullToAbsent) {
    final map = <String, Expression>{};
    map['game_id'] = Variable<String>(gameId);
    map['launcher'] = Variable<String>(launcher);
    if (!nullToAbsent || factsJson != null) {
      map['facts_json'] = Variable<String>(factsJson);
    }
    if (!nullToAbsent || settingsJson != null) {
      map['settings_json'] = Variable<String>(settingsJson);
    }
    map['prefix_id'] = Variable<String>(prefixId);
    map['updated_at'] = Variable<DateTime>(updatedAt);
    return map;
  }

  GameLaunchProfilesCompanion toCompanion(bool nullToAbsent) {
    return GameLaunchProfilesCompanion(
      gameId: Value(gameId),
      launcher: Value(launcher),
      factsJson: factsJson == null && nullToAbsent
          ? const Value.absent()
          : Value(factsJson),
      settingsJson: settingsJson == null && nullToAbsent
          ? const Value.absent()
          : Value(settingsJson),
      prefixId: Value(prefixId),
      updatedAt: Value(updatedAt),
    );
  }

  factory GameLaunchProfile.fromJson(
    Map<String, dynamic> json, {
    ValueSerializer? serializer,
  }) {
    serializer ??= driftRuntimeOptions.defaultSerializer;
    return GameLaunchProfile(
      gameId: serializer.fromJson<String>(json['gameId']),
      launcher: serializer.fromJson<String>(json['launcher']),
      factsJson: serializer.fromJson<String?>(json['factsJson']),
      settingsJson: serializer.fromJson<String?>(json['settingsJson']),
      prefixId: serializer.fromJson<String>(json['prefixId']),
      updatedAt: serializer.fromJson<DateTime>(json['updatedAt']),
    );
  }
  @override
  Map<String, dynamic> toJson({ValueSerializer? serializer}) {
    serializer ??= driftRuntimeOptions.defaultSerializer;
    return <String, dynamic>{
      'gameId': serializer.toJson<String>(gameId),
      'launcher': serializer.toJson<String>(launcher),
      'factsJson': serializer.toJson<String?>(factsJson),
      'settingsJson': serializer.toJson<String?>(settingsJson),
      'prefixId': serializer.toJson<String>(prefixId),
      'updatedAt': serializer.toJson<DateTime>(updatedAt),
    };
  }

  GameLaunchProfile copyWith({
    String? gameId,
    String? launcher,
    Value<String?> factsJson = const Value.absent(),
    Value<String?> settingsJson = const Value.absent(),
    String? prefixId,
    DateTime? updatedAt,
  }) => GameLaunchProfile(
    gameId: gameId ?? this.gameId,
    launcher: launcher ?? this.launcher,
    factsJson: factsJson.present ? factsJson.value : this.factsJson,
    settingsJson: settingsJson.present ? settingsJson.value : this.settingsJson,
    prefixId: prefixId ?? this.prefixId,
    updatedAt: updatedAt ?? this.updatedAt,
  );
  GameLaunchProfile copyWithCompanion(GameLaunchProfilesCompanion data) {
    return GameLaunchProfile(
      gameId: data.gameId.present ? data.gameId.value : this.gameId,
      launcher: data.launcher.present ? data.launcher.value : this.launcher,
      factsJson: data.factsJson.present ? data.factsJson.value : this.factsJson,
      settingsJson: data.settingsJson.present
          ? data.settingsJson.value
          : this.settingsJson,
      prefixId: data.prefixId.present ? data.prefixId.value : this.prefixId,
      updatedAt: data.updatedAt.present ? data.updatedAt.value : this.updatedAt,
    );
  }

  @override
  String toString() {
    return (StringBuffer('GameLaunchProfile(')
          ..write('gameId: $gameId, ')
          ..write('launcher: $launcher, ')
          ..write('factsJson: $factsJson, ')
          ..write('settingsJson: $settingsJson, ')
          ..write('prefixId: $prefixId, ')
          ..write('updatedAt: $updatedAt')
          ..write(')'))
        .toString();
  }

  @override
  int get hashCode => Object.hash(
    gameId,
    launcher,
    factsJson,
    settingsJson,
    prefixId,
    updatedAt,
  );
  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      (other is GameLaunchProfile &&
          other.gameId == this.gameId &&
          other.launcher == this.launcher &&
          other.factsJson == this.factsJson &&
          other.settingsJson == this.settingsJson &&
          other.prefixId == this.prefixId &&
          other.updatedAt == this.updatedAt);
}

class GameLaunchProfilesCompanion extends UpdateCompanion<GameLaunchProfile> {
  final Value<String> gameId;
  final Value<String> launcher;
  final Value<String?> factsJson;
  final Value<String?> settingsJson;
  final Value<String> prefixId;
  final Value<DateTime> updatedAt;
  final Value<int> rowid;
  const GameLaunchProfilesCompanion({
    this.gameId = const Value.absent(),
    this.launcher = const Value.absent(),
    this.factsJson = const Value.absent(),
    this.settingsJson = const Value.absent(),
    this.prefixId = const Value.absent(),
    this.updatedAt = const Value.absent(),
    this.rowid = const Value.absent(),
  });
  GameLaunchProfilesCompanion.insert({
    required String gameId,
    this.launcher = const Value.absent(),
    this.factsJson = const Value.absent(),
    this.settingsJson = const Value.absent(),
    required String prefixId,
    required DateTime updatedAt,
    this.rowid = const Value.absent(),
  }) : gameId = Value(gameId),
       prefixId = Value(prefixId),
       updatedAt = Value(updatedAt);
  static Insertable<GameLaunchProfile> custom({
    Expression<String>? gameId,
    Expression<String>? launcher,
    Expression<String>? factsJson,
    Expression<String>? settingsJson,
    Expression<String>? prefixId,
    Expression<DateTime>? updatedAt,
    Expression<int>? rowid,
  }) {
    return RawValuesInsertable({
      if (gameId != null) 'game_id': gameId,
      if (launcher != null) 'launcher': launcher,
      if (factsJson != null) 'facts_json': factsJson,
      if (settingsJson != null) 'settings_json': settingsJson,
      if (prefixId != null) 'prefix_id': prefixId,
      if (updatedAt != null) 'updated_at': updatedAt,
      if (rowid != null) 'rowid': rowid,
    });
  }

  GameLaunchProfilesCompanion copyWith({
    Value<String>? gameId,
    Value<String>? launcher,
    Value<String?>? factsJson,
    Value<String?>? settingsJson,
    Value<String>? prefixId,
    Value<DateTime>? updatedAt,
    Value<int>? rowid,
  }) {
    return GameLaunchProfilesCompanion(
      gameId: gameId ?? this.gameId,
      launcher: launcher ?? this.launcher,
      factsJson: factsJson ?? this.factsJson,
      settingsJson: settingsJson ?? this.settingsJson,
      prefixId: prefixId ?? this.prefixId,
      updatedAt: updatedAt ?? this.updatedAt,
      rowid: rowid ?? this.rowid,
    );
  }

  @override
  Map<String, Expression> toColumns(bool nullToAbsent) {
    final map = <String, Expression>{};
    if (gameId.present) {
      map['game_id'] = Variable<String>(gameId.value);
    }
    if (launcher.present) {
      map['launcher'] = Variable<String>(launcher.value);
    }
    if (factsJson.present) {
      map['facts_json'] = Variable<String>(factsJson.value);
    }
    if (settingsJson.present) {
      map['settings_json'] = Variable<String>(settingsJson.value);
    }
    if (prefixId.present) {
      map['prefix_id'] = Variable<String>(prefixId.value);
    }
    if (updatedAt.present) {
      map['updated_at'] = Variable<DateTime>(updatedAt.value);
    }
    if (rowid.present) {
      map['rowid'] = Variable<int>(rowid.value);
    }
    return map;
  }

  @override
  String toString() {
    return (StringBuffer('GameLaunchProfilesCompanion(')
          ..write('gameId: $gameId, ')
          ..write('launcher: $launcher, ')
          ..write('factsJson: $factsJson, ')
          ..write('settingsJson: $settingsJson, ')
          ..write('prefixId: $prefixId, ')
          ..write('updatedAt: $updatedAt, ')
          ..write('rowid: $rowid')
          ..write(')'))
        .toString();
  }
}

abstract class _$AppDatabase extends GeneratedDatabase {
  _$AppDatabase(QueryExecutor e) : super(e);
  late final $GamesTable games = $GamesTable(this);
  late final $PlaySessionsTable playSessions = $PlaySessionsTable(this);
  late final $GameMetadataSourcesTable gameMetadataSources =
      $GameMetadataSourcesTable(this);
  late final $GameLaunchProfilesTable gameLaunchProfiles =
      $GameLaunchProfilesTable(this);
  late final Index idxSessionGameStart = Index(
    'idx_session_game_start',
    'CREATE INDEX idx_session_game_start ON play_sessions (game_id, start_time)',
  );
  @override
  Iterable<TableInfo<Table, Object?>> get allTables =>
      allSchemaEntities.whereType<TableInfo<Table, Object?>>();
  @override
  List<DatabaseSchemaEntity> get allSchemaEntities => [
    games,
    playSessions,
    gameMetadataSources,
    gameLaunchProfiles,
    idxSessionGameStart,
  ];
  @override
  StreamQueryUpdateRules get streamUpdateRules => const StreamQueryUpdateRules([
    WritePropagation(
      on: TableUpdateQuery.onTableName(
        'games',
        limitUpdateKind: UpdateKind.delete,
      ),
      result: [TableUpdate('play_sessions', kind: UpdateKind.delete)],
    ),
    WritePropagation(
      on: TableUpdateQuery.onTableName(
        'games',
        limitUpdateKind: UpdateKind.delete,
      ),
      result: [TableUpdate('game_metadata_sources', kind: UpdateKind.delete)],
    ),
    WritePropagation(
      on: TableUpdateQuery.onTableName(
        'games',
        limitUpdateKind: UpdateKind.delete,
      ),
      result: [TableUpdate('game_launch_profiles', kind: UpdateKind.delete)],
    ),
  ]);
  @override
  DriftDatabaseOptions get options =>
      const DriftDatabaseOptions(storeDateTimeAsText: true);
}
