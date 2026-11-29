BUCKETS = 100


def bucket(flag_name, user_id):
    return hash(f"{flag_name}:{user_id}") % BUCKETS


def is_enabled_for(flag, user_id):
    if not flag.enabled:
        return False
    if user_id in flag.allow_users:
        return True
    return bucket(flag.name, user_id) < flag.percent
