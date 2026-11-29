from collections import Counter


class ExposureLog:
    """Counts which variant each flag served, for the analytics export."""

    def __init__(self):
        self._counts = Counter()
        self._users = {}

    def record(self, flag_name, user_id, served):
        self._counts[(flag_name, served)] += 1
        self._users.setdefault(flag_name, set()).add(user_id)

    def served(self, flag_name, value):
        return self._counts[(flag_name, value)]

    def unique_users(self, flag_name):
        return len(self._users.get(flag_name, ()))

    def report(self):
        lines = []
        for flag_name in sorted(self._users):
            on = self.served(flag_name, True)
            off = self.served(flag_name, False)
            total = on + off
            share = 100.0 * on / total if total else 0.0
            lines.append(f"{flag_name}: on={on} off={off} ({share:.1f}% on, {self.unique_users(flag_name)} users)")
        return "\n".join(lines)
