import sqlite3

from clinic.runner import Migrator
from clinic.schema import MIGRATIONS


def open_clinic(path=":memory:"):
    conn = sqlite3.connect(path)
    conn.row_factory = sqlite3.Row
    Migrator(conn, MIGRATIONS).migrate()
    return Clinic(conn)


class Clinic:
    def __init__(self, conn):
        self.conn = conn

    def register(self, name, phone=None, email=None):
        cur = self.conn.execute(
            "INSERT INTO patients (name, phone, email) VALUES (?, ?, ?)",
            (name, phone, email),
        )
        self.conn.commit()
        return cur.lastrowid

    def book(self, patient_id, doctor_id, starts_at, notes=""):
        cur = self.conn.execute(
            "INSERT INTO appointments (patient_id, doctor_id, starts_at, notes) "
            "VALUES (?, ?, ?, ?)",
            (patient_id, doctor_id, starts_at, notes),
        )
        self.conn.commit()
        return cur.lastrowid

    def agenda(self, doctor_id):
        rows = self.conn.execute(
            "SELECT a.starts_at, p.name, p.phone FROM appointments a "
            "JOIN patients p ON p.id = a.patient_id "
            "WHERE a.doctor_id = ? ORDER BY a.starts_at",
            (doctor_id,),
        ).fetchall()
        return [dict(r) for r in rows]
