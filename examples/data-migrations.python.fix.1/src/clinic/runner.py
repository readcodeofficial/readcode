import sqlite3


class Migrator:
    def __init__(self, conn, migrations):
        self.conn = conn
        self.migrations = migrations
        self.conn.execute(
            "CREATE TABLE IF NOT EXISTS schema_migrations (name TEXT PRIMARY KEY)"
        )
        self.conn.commit()

    def applied(self):
        rows = self.conn.execute("SELECT name FROM schema_migrations").fetchall()
        return {row[0] for row in rows}

    def pending(self):
        done = self.applied()
        return [name for name in sorted(self.migrations) if name not in done]

    def migrate(self):
        ran = []
        for name in self.pending():
            script = (
                "BEGIN;\n"
                + self.migrations[name]
                + f"\nINSERT INTO schema_migrations (name) VALUES ('{name}');\nCOMMIT;"
            )
            try:
                self.conn.executescript(script)
            except sqlite3.Error:
                self.conn.rollback()
                raise
            ran.append(name)
        return ran
