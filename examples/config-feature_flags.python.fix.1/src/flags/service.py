from flags.exposure import ExposureLog
from flags.rollout import is_enabled_for
from flags.store import parse_flags


class FlagService:
    def __init__(self, raw_config, exposures=None):
        self._flags = parse_flags(raw_config)
        self.exposures = exposures if exposures is not None else ExposureLog()

    def enabled(self, flag_name, user_id):
        flag = self._flags.get(flag_name)
        if flag is None:
            return False
        result = is_enabled_for(flag, user_id)
        self.exposures.record(flag_name, user_id, result)
        return result

    def snapshot(self, user_id):
        return {name: is_enabled_for(flag, user_id) for name, flag in sorted(self._flags.items())}

    def checkout_variant(self, user_id):
        return "v2" if self.enabled("new_checkout", user_id) else "v1"

    def names(self):
        return sorted(self._flags)
