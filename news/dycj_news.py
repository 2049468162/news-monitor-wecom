#!/usr/bin/env python3
# yicai_yikuaiping.py
import requests
from datetime import datetime

# 接口（固定）
URL = (
    "https://search.yicai.com/api/appsearch/"
    "?keys=壹快评"
    "&encrypt=b4e897f35eec30b1d6cc0673477fd3d33b9336a1"
    "&pagesize=20&page=0&source=android&contenttype=1"
)
SY_API_URL =  (
    "https://appcdn.yicai.com/handler/app/GetNewsListByChannelId.ashx"
    "?cid=48"          # 壹快评频道
    "&pagesize=27"
    "&page=1"
    "&check=7d9a0696b80715e0432b265d4e984d18"
    "&chaintype=1"
)

# 把 curl 里的 Header 搬过来
HEADERS = {
    "User-Agent": "okhttp/3.12.0",
    "Connection": "Keep-Alive",
    "Accept-Encoding": "gzip",
}
def get_latest_sy():
    """返回第一财经“壹快评”频道最新一条 dict"""
    resp = requests.get(SY_API_URL, headers=HEADERS, timeout=10)
    resp.raise_for_status()

    data = resp.json()
    latest_item = None
    latest_time = None
    for item in data:
        if latest_time is None or item["CreateDate"] > latest_time:
            latest_item = item
            latest_time = item["CreateDate"]
    title = latest_item["NewsTitle"]
    url = latest_item["ShareUrl"]
    return title, None, url, None



def get_latest_yikuaiping():
    """返回第一财经“壹快评”频道最新一条 dict"""
    resp = requests.get(URL, headers=HEADERS, timeout=10)
    resp.raise_for_status()

    data = resp.json()
    latest_item = None
    latest_time = None
    for item in data["result"]:
        if latest_time is None or item["creationDate"] > latest_time:
            latest_item = item
            latest_time = item["creationDate"]


    title = latest_item["title"]
    url = latest_item["url"]
    return title, None, url, None


if __name__ == "__main__":
    result = get_latest_yikuaiping()
    if result:
        title, _, url, pub_time = result
        print(f"标题: {title}")
        print(f"链接: {url}")
    else:
        print("未获取到文章")
    result = get_latest_sy()
    if result:
        title, _, url, pub_time = result
        print(f"标题: {title}")
        print(f"链接: {url}")
    else:
        print("未获取到文章")