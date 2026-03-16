# ycwb_110006.py
import requests
from datetime import datetime

# 接口（固定）
URL = (
    "https://6api.ycwb.com/app_if/getArticlesNew"
    "?columnId=110006&lastFileId=0&page=0&adv=1&typeScreen=0"
    "&subColId=110006&posionColumnID=0&appVersion=android9.5.1"
    "&curVersions=2&appID=1&siteId=2&longitude=0.0&latitude=0.0"
    "&device=f4ac0cc372ab13a6&deviceInfo=android12"
    "&timestamp=1756886757031&random=32643"
    "&signature=744d4eaa1c4924e4ffab0ab82346c721023a55f2e3d0a7d69d7220fbccb32f61"
)

# 把 curl 里的 Header 搬过来
HEADERS = {
    "User-Agent": "Dart/3.2 (dart:io)",
    "Accept-Encoding": "gzip",
    "fid": "751c9a59827c7e3baa51bf6b5767cd35ba05b4cf3068a7ad25a7d7d32d942a30",
}


def get_latest_ycwb():
    """返回羊城晚报 110006 栏目最新一条 dict"""
    resp = requests.get(URL, headers=HEADERS, timeout=10)
    resp.raise_for_status()

    data = resp.json()
    articles = []

    for item in data["data"]["list"]:
        if item.get("colID") == 203468:
            # print(item["title"],item["url"])
            return item["title"], None, item["url"], None

    return None


if __name__ == "__main__":
    result = get_latest_ycwb()
    if result:
        title, _, url, pub_time = result
        print(f"标题: {title}")
        print(f"链接: {url}")
    else:
        print("未获取到文章")