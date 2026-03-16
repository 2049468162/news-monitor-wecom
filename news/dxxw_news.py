# hntv_sidepage.py
import re
import requests

URL = "https://pubmod.hntv.tv/plugins-config/appconfig/contentSidepageV2"

# 原样照搬 curl 里的请求头
HEADERS = {
    "User-Agent": "Mozilla/5.0 (Linux; Android 12; 2211133C Build/V417IR; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/101.0.4951.61 Mobile Safari/537.36",
    "Accept": "application/json, text/plain, */*",
    "Accept-Encoding": "gzip, deflate",
    "Pragma": "no-cache",
    "Cache-Control": "no-cache",
    "Origin": "https://static.hntv.tv",
    "X-Requested-With": "com.hnr.dxxw",
    "Sec-Fetch-Site": "same-site",
    "Sec-Fetch-Mode": "cors",
    "Sec-Fetch-Dest": "empty",
    "Referer": "https://static.hntv.tv/",
    "Accept-Language": "zh-CN,zh;q=0.9,en-US;q=0.8,en;q=0.7",
}

# 固定查询参数（curl 里 ? 后面的串）
PARAMS = {
    "onLine": 1,
    "pageNo": 1,
    "pageSize": 100,
    "sliderType": 18,
    "tenantId": 1,
}


def get_latest_fp():
    """返回 NSDD 频道最新一条 dict"""
    resp = requests.get(URL, headers=HEADERS, params=PARAMS, timeout=10)
    resp.raise_for_status()

    data = resp.json()
    # 接口第一层是列表，最新一条在 index 0
    item = data["result"][0].get("articles", [{}])[0]

    title = item["title"]
    url = item["shareUrl"]


    return title, None, url, None
def get_latest_zt():
    """返回 NSDD 频道最新一条 dict"""
    resp = requests.get(URL, headers=HEADERS, params=PARAMS, timeout=10)
    resp.raise_for_status()

    data = resp.json()
    # 接口第一层是列表，最新一条在 index 0
    item = data["result"][1].get("articles", [{}])[0]

    title = item["title"]
    url = item["shareUrl"]


    return title, None, url, None


if __name__ == "__main__":
    result = get_latest_fp()
    if result:
        title, _, url, pub_time = result
        print(f"标题: {title}")
        print(f"链接: {url}")
       
    else:
        print("未获取到文章")
    result = get_latest_zt()
    if result:
        title, _, url, pub_time = result
        print(f"标题: {title}")
        print(f"链接: {url}")
       
    else:
        print("未获取到文章")
