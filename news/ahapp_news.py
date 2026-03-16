# ahnews_col4307.py
import requests

URL = "https://appif.ahnews.com.cn/app_if/getArticlesNew"
PARAMS = {
    "columnId": 4307,
    "lastFileId": 0,
    "page": 0,
    "adv": 1,
    "typeScreen": 0,
    "subColId": 4307,
    "posionColumnID": 0,
    "appVersion": "android2.4.1",
    "curVersions": 2,
    "appID": 1,
    "siteId": 3,
    "longitude": 0.0,
    "latitude": 0.0,
    "location": "",
    "device": "64665896aa0dda71",
    "deviceInfo": "android13",
    "timestamp": 1763429947942,
    "random": 329885,
    "signature": "63f4a79625953100ed63f7895561dea6227f5dde767d847852c2e060742e4243",
}

HEADERS = {
    "User-Agent": "Dart/3.1 (dart:io)",
    "Accept-Encoding": "gzip",
}

def get_latest_ah4307():
    """返回安徽日报 4307 栏目最新一条新闻 (title, url)"""
    resp = requests.get(URL, headers=HEADERS, params=PARAMS, timeout=10)
    resp.raise_for_status()
    data = resp.json()

    item = data["data"]["list"][0]          # 最新一条
    title = item["title"]
    url = item["shareUrl"] or item["htmlUrl"] or item["url"]
    return title,None ,url,None
def get_latest_ah43071():
    """返回安徽日报 4307 栏目最新一条新闻 (title, url)"""
    resp = requests.get(URL, headers=HEADERS, params=PARAMS, timeout=10)
    resp.raise_for_status()
    data = resp.json()

    item = data["data"]["list"][1]          # 最新一条
    title = item["title"]
    url = item["shareUrl"] or item["htmlUrl"] or item["url"]
    return title,None ,url,None

if __name__ == "__main__":
    title,_, url, _ = get_latest_ah4307()
    print(f"标题: {title}")
    print(f"链接: {url}")