import 'package:sqflite/sqflite.dart';
import 'package:path/path.dart';

const _dbVersion = 1;
const _dbName = 'flashcards.db';

Future<Database> openAppDatabase() async {
  final path = join(await getDatabasesPath(), _dbName);
  return openDatabase(path, version: _dbVersion, onCreate: _onCreate);
}

Future<void> _onCreate(Database db, int version) async {
  await db.execute('''
    CREATE TABLE sets (
      id TEXT PRIMARY KEY,
      learner_id TEXT NOT NULL,
      name TEXT NOT NULL,
      version INTEGER NOT NULL DEFAULT 0,
      deleted_at TEXT,
      created_at TEXT NOT NULL,
      updated_at TEXT NOT NULL
    )
  ''');
  await db.execute('''
    CREATE TABLE cards (
      id TEXT PRIMARY KEY,
      set_id TEXT NOT NULL,
      learner_id TEXT NOT NULL,
      position INTEGER NOT NULL DEFAULT 0,
      version INTEGER NOT NULL DEFAULT 0,
      deleted_at TEXT,
      created_at TEXT NOT NULL,
      updated_at TEXT NOT NULL
    )
  ''');
  await db.execute('''
    CREATE TABLE sides (
      id TEXT PRIMARY KEY,
      card_id TEXT NOT NULL,
      position INTEGER NOT NULL,
      content TEXT NOT NULL,
      created_at TEXT NOT NULL,
      updated_at TEXT NOT NULL,
      UNIQUE(card_id, position)
    )
  ''');
  await db.execute('''
    CREATE TABLE review_marks (
      id TEXT PRIMARY KEY,
      learner_id TEXT NOT NULL,
      card_id TEXT NOT NULL,
      known INTEGER NOT NULL,
      created_at TEXT NOT NULL,
      updated_at TEXT NOT NULL
    )
  ''');
  await db.execute('''
    CREATE TABLE mutation_queue (
      id TEXT PRIMARY KEY,
      type TEXT NOT NULL,
      payload TEXT NOT NULL,
      occurred_at TEXT NOT NULL,
      synced INTEGER NOT NULL DEFAULT 0
    )
  ''');
  await db.execute('''
    CREATE TABLE sync_checkpoint (
      id INTEGER PRIMARY KEY CHECK (id = 1),
      synced_at TEXT
    )
  ''');
}
