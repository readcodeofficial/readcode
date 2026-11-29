from blog.orm import Field, Model


class Post(Model):
    table = "posts"
    fields = {
        "title": Field(),
        "body": Field(default=""),
        "status": Field(default="draft"),
        "tags": Field("json", default=[]),
        "meta": Field("json", default={}),
    }
