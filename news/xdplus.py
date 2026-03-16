# xdplus_news.py
import requests
from datetime import datetime


def get_latest_xdplus_news():
    """
    获取 萧山+/app_if 栏目 columnId=28 的最新一条新闻
    返回: (title, publish_time_str, url, None)
    """
    base_url = "https://appif.xdplus.cn/app_if/getArticlesNew"

    params = {
        "columnId": "28",
        "lastFileId": "0",
        "page": "0",
        "adv": "1",
        "typeScreen": "0",
        "subColId": "28",
        "posionColumnID": "0",
        "appVersion": "android3.3.7",
        "curVersions": "2",
        "appID": "1",
        "siteId": "1",
        "longitude": "0.0",
        "latitude": "0.0",
        "location": "",  # 对应 &location
        "device": "5ea19222f3ce1329",
        "deviceInfo": "android13",
        "timestamp": "1765351513525",  # 2025-12-10 15:25:13.525 UTC+8
        "random": "687145",
        "signature": "282fceaf1ab2b74845da619defea11e579ecd6f2bfb478c50be8155fddf63a03"
    }

    headers = {
        "User-Agent": "Dart/3.2 (dart:io)",
        "Accept-Encoding": "gzip",
        "fid": "9998dc19b0d12d6811b2c2682ea6117850cb91ac38f1998453fd67b72e62c487",
        "token": "f11d9e82b4074d61a064d36b4707878e",
    }

    try:
        resp = requests.get(base_url, headers=headers, params=params, timeout=10)
        resp.raise_for_status()
        data = resp.json()

        # 根据你之前提供的响应：{"message":"没有权限","status":10111}
        # 成功时应有 status == 200 或类似，且包含 articles 列表


        articles = data.get("data", {}).get("list", [])
        if not articles:
            return None

        latest = articles[0]

        title = latest.get("title", "")
        url = latest.get("shareUrl", "") 

    

        return title, None, url, None

    except Exception as e:
        print(f"[ERROR] 获取萧山+新闻失败: {e}")
        return None


if __name__ == "__main__":
    result = get_latest_xdplus_news()
    if result:
        title, pub_time, url, _ = result
        print(f"标题: {title}")
        if pub_time:
            print(f"发布时间: {pub_time}")
        print(f"链接: {url}")
    else:
        print("未获取到萧山+文章（可能因权限或签名失效）")