# bjd_xinwen.py
import requests
from datetime import datetime

URL = "https://xinwen.bjd.com.cn/columns/5b16573ae4b02a9fe2d558fb/pages/0/mini/stories.json"
HEADERS = {
    "User-Agent": "bei jing ri bao JSB",
    "Accept-Encoding": "gzip",
    "log-header": "I am the log request header.",
    "anonymtoken": (
        "eyJ1dWlkIjoiNjhiN2M1MThlNGIwM2U1OTBkNTBjOThmIiwibmlja25hbWUiOiJtZmtmZnciLC"
        "JpbWVpIjoiN2MyOTQzNjdlM2FhMDQxNiIsImNyZWF0ZWQiOjE3NTY4NzQwMDgwODh9"
    ),
    "app_key": "newsroom-cms",
    "app_secret": "fiipqFJ6SAcrlIs5yypz",
    "client-type": "app",
}


def get_latest_bjd_ruiping(limit: int = 5):
    """
    取前 limit 条数据中标题含“锐评”的文章，
    按 updated 倒序，返回最新一条 (title, url, updated)
    """
    resp = requests.get(URL, headers=HEADERS, timeout=10)
    resp.raise_for_status()

    stories = resp.json().get("data", {}).get("storyList", [])[:limit]

    # 过滤“锐评”并按 updated 倒序
    ruiping = [
        s for s in stories
        if "锐评" in s.get("title", "")
    ]
    ruiping.sort(key=lambda s: s.get("updated", 0), reverse=True)

    if not ruiping:
        return None

    item = ruiping[0]
    title = item["title"]
    url = item["url"]

    return title, None, url, None


if __name__ == "__main__":
    result = get_latest_bjd_ruiping()
    if result:
        title, _, url, updated = result
        print(f"标题: {title}")
        print(f"链接: {url}")
    else:
        print("未获取到含“锐评”的文章")