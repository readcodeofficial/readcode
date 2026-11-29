import json


class Field:
    def __init__(self, kind="text", default=None):
        self.kind = kind
        self.default = default

    def get_default(self):
        return self.default

    def to_db(self, value):
        return json.dumps(value) if self.kind == "json" else value

    def from_db(self, value):
        return json.loads(value) if self.kind == "json" else value

    def sql_type(self):
        return "TEXT"


class Model:
    table = ""
    fields = {}

    def __init__(self, **values):
        self.id = values.pop("id", None)
        for name, field in self.fields.items():
            setattr(self, name, values[name] if name in values else field.get_default())

    def __repr__(self):
        shown = ", ".join(f"{n}={getattr(self, n)!r}" for n in self.fields)
        return f"{type(self).__name__}(id={self.id}, {shown})"


class Session:
    def __init__(self, conn):
        self.conn = conn

    def create_table(self, cls):
        cols = ", ".join(f"{n} {f.sql_type()}" for n, f in cls.fields.items())
        self.conn.execute(
            f"CREATE TABLE IF NOT EXISTS {cls.table} (id INTEGER PRIMARY KEY, {cols})"
        )

    def save(self, obj):
        names = list(obj.fields)
        values = [obj.fields[n].to_db(getattr(obj, n)) for n in names]
        if obj.id is None:
            marks = ", ".join("?" for _ in names)
            cur = self.conn.execute(
                f"INSERT INTO {obj.table} ({', '.join(names)}) VALUES ({marks})", values
            )
            obj.id = cur.lastrowid
        else:
            sets = ", ".join(f"{n} = ?" for n in names)
            self.conn.execute(
                f"UPDATE {obj.table} SET {sets} WHERE id = ?", values + [obj.id]
            )
        self.conn.commit()
        return obj

    def _build(self, cls, row):
        values = {n: f.from_db(row[n]) for n, f in cls.fields.items()}
        return cls(id=row["id"], **values)

    def get(self, cls, obj_id):
        row = self.conn.execute(
            f"SELECT * FROM {cls.table} WHERE id = ?", (obj_id,)
        ).fetchone()
        return self._build(cls, row) if row else None

    def find(self, cls, **filters):
        where = " AND ".join(f"{n} = ?" for n in filters) or "1 = 1"
        rows = self.conn.execute(
            f"SELECT * FROM {cls.table} WHERE {where} ORDER BY id", list(filters.values())
        ).fetchall()
        return [self._build(cls, r) for r in rows]
