import sqlite3

SCHEMA = """
CREATE TABLE IF NOT EXISTS seats (
    seat TEXT PRIMARY KEY,
    holder TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS attempts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    seat TEXT NOT NULL,
    who TEXT NOT NULL
);
"""


def init_schema(path):
    conn = sqlite3.connect(path)
    conn.executescript(SCHEMA)
    conn.close()


def make_factory(path):
    def factory():
        conn = sqlite3.connect(path, check_same_thread=False)
        conn.row_factory = sqlite3.Row
        return conn

    return factory
