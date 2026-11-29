class OrderRepo:
    def __init__(self, conn):
        self.conn = conn

    def place(self, customer, placed_on, lines):
        cur = self.conn.execute(
            "INSERT INTO orders (customer, placed_on) VALUES (?, ?)", (customer, placed_on)
        )
        order_id = cur.lastrowid
        self.conn.executemany(
            "INSERT INTO order_items (order_id, sku, qty, unit_cents) VALUES (?, ?, ?, ?)",
            [(order_id, sku, qty, price) for sku, qty, price in lines],
        )
        self.conn.commit()
        return order_id

    def recent_orders(self, customer, limit):
        return self.conn.execute(
            "SELECT id, customer, placed_on FROM orders WHERE customer = ? "
            "ORDER BY id DESC LIMIT ?",
            (customer, limit),
        ).fetchall()

    def items_for(self, order_id):
        rows = self.conn.execute(
            "SELECT sku, qty, unit_cents FROM order_items WHERE order_id = ? ORDER BY id",
            (order_id,),
        ).fetchall()
        return [dict(r) for r in rows]

    def orders_with_items(self, customer, limit=20):
        orders = []
        for row in self.recent_orders(customer, limit):
            order = dict(row)
            order["items"] = self.items_for(row["id"])
            orders.append(order)
        return orders
