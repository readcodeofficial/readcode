from shop.repo import OrderRepo


def order_total(order):
    return sum(i["qty"] * i["unit_cents"] for i in order["items"])


class OrderHistory:
    def __init__(self, conn):
        self.repo = OrderRepo(conn)

    def for_customer(self, customer, limit=20):
        history = []
        for order in self.repo.orders_with_items(customer, limit):
            history.append(
                {
                    "id": order["id"],
                    "placed_on": order["placed_on"],
                    "lines": len(order["items"]),
                    "total_cents": order_total(order),
                }
            )
        return history

    def lifetime_spend(self, customer):
        return sum(h["total_cents"] for h in self.for_customer(customer, limit=1000))
