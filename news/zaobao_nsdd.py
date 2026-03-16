# zaobao_nsdd.py
import requests
from datetime import datetime

# 频道接口（固定，和 curl 完全一致）


# 把 curl 里那一长串 Header 原样搬过来即可
HEADERS = {
    "User-Agent": "Zaobao (Linux; Android 12; NCO-AL00 Build/V417IR release-keys; 1080x1920; x86_64) version/4.4.8 Language/zh-CN",
    "Connection": "Keep-Alive",
    "Accept-Encoding": "gzip",
    "Cache-Control": "public, max-age=2592000",
    "__retry_request_tag__": "false",
    "X-Sign-Timestamp": "2025-09-03T03:21:51",
    "X-Sign-Nonce": "781WS601",
    "X-Sign-Signature": "b7411a67d31e3e6becb6f51904b31a8551d873965a2136e4a173c0d24c3f2eeb",
    "X-Sign-App-id": "android-app",
    "x-user-ssid": "ad32e1cd-5f2a-4af5-a224-8bc7e66bf151",
    "If-Modified-Since": "Wed, 03 Sep 2025 03:18:30 GMT",
}

# 固定查询串
PARAMS = {
    "page": 1,
    "platform": "Android",
    "version": "4.4.8",
    "apiVersion": "1.2",
}


def get_latest_nsdd():
    """返回 NSDD 频道最新一条 dict"""
    resp = requests.get("https://nsdd.zaobao.com/appapi/feed/section/zb/News/China", headers=HEADERS, params=PARAMS, timeout=10)
    resp.raise_for_status()

    data = resp.json()
    # 接口第一层是列表，最新一条在 index 0
    item = data["data"][0].get("item", {}).get("articleData", {})

    title = item["headline"]
    url = item["url"]


    return title, None, url, None


def get_latest_js():
    """返回 NSDD 频道最新一条 dict"""
    resp = requests.get("https://nsdd.zaobao.com/appapi/feed/section/zb/Realtime/China", headers=HEADERS, params=PARAMS, timeout=10)
    resp.raise_for_status()

    data = resp.json()
    # 接口第一层是列表，最新一条在 index 0
    item = data["data"][0].get("item", {}).get("articleData", {})

    title = item["headline"]
    url = item["url"]


    return title, None, url, None



if __name__ == "__main__":
    result = get_latest_nsdd()
    if result:
        title, _, url, pub_time = result
        print(f"标题: {title}")
        print(f"链接: {url}")
       
    else:
        print("未获取到文章")
    result = get_latest_js()
    if result:
        title, _, url, pub_time = result
        print(f"标题: {title}")
        print(f"链接: {url}")
       
    else:
        print("未获取到文章")