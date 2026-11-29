import sqlite3

SCHEMA = """
CREATE TABLE orders (
    id INTEGER PRIMARY KEY,
    customer TEXT NOT NULL,
    placed_on TEXT NOT NULL
);
CREATE TABLE order_items (
    id INTEGER PRIMARY KEY,
    order_id INTEGER NOT NULL REFERENCES orders(id),
    sku TEXT NOT NULL,
    qty INTEGER NOT NULL,
    unit_cents INTEGER NOT NULL
);
CREATE INDEX idx_orders_customer ON orders(customer, id);
CREATE INDEX idx_items_order ON order_items(order_id);
"""


class QueryLog:
    """Records every statement the connection executes."""

    def __init__(self, conn):
        self.statements = []
        conn.set_trace_callback(self.statements.append)

    def selects(self):
        return [s for s in self.statements if s.lstrip().upper().startswith("SELECT")]

    def clear(self):
        self.statements.clear()


def connect():
    conn = sqlite3.connect(":memory:")
    conn.row_factory = sqlite3.Row
    conn.executescript(SCHEMA)
    return conn
