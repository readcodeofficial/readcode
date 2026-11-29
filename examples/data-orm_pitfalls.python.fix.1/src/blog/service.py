import sqlite3

from blog.models import Post
from blog.orm import Session


def open_blog():
    conn = sqlite3.connect(":memory:")
    conn.row_factory = sqlite3.Row
    session = Session(conn)
    session.create_table(Post)
    return Blog(session)


class Blog:
    def __init__(self, session):
        self.session = session

    def new_draft(self, title, body="", tags=()):
        post = Post(title=title, body=body)
        for tag in tags:
            post.tags.append(tag.strip().lower())
        return self.session.save(post)

    def add_tag(self, post_id, tag):
        post = self.session.get(Post, post_id)
        if tag not in post.tags:
            post.tags.append(tag)
            self.session.save(post)
        return post

    def publish(self, post_id):
        post = self.session.get(Post, post_id)
        post.status = "published"
        post.meta["published_by"] = "editor"
        return self.session.save(post)

    def tagged(self, tag):
        return [p for p in self.session.find(Post) if tag in p.tags]
