# cqcb_news.py
import requests
from datetime import datetime

# 固定请求头（从 curl 复制）
HEADERS = {
    "User-Agent": "Mozilla/5.0 (Linux; Android 12; 2211133C Build/V417IR; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/101.0.4951.61 Mobile Safari/537.36; HFWSH /SHANGYOU_UIWebView;version4.5;kudou/android",
    "Accept-Encoding": "gzip",
    "clientos": "Android",
    "brand": "Xiaomi 2211133C",
    "appversion": "7.3.1",
    "authorization": "",
    "os": "Android 12",
    "appversioncode": "7310",
    "appkey": "c189849516451cd3c386e71bc655853d",
    "imei": "65ff898e377b9a02373d99ecf55b4f12",
    "udid": "6907cb1d64ef1a32f658c2bfbaac59cf",
    "devicetoken": "Am84miLNxNUNRPKbGUPALVzMiAqLpA7N6eWLI0irkDsk",
}

# 固定查询参数（注意：signature 和 timestamp 是关键，这里使用你 curl 中的值）
PARAMS = {
    "columnId": 7749,
    "page": 1,
    "signature": "3cbdce326448598302f895a5f804b0e8",
    "timestamp": "1765251435669",  # 对应时间约为 2025-12-09 11:37:15 UTC+8
}

PARAMS1 = {
    "columnId": 7752,
    "page": 1,
    "signature": "3cbdce326448598302f895a5f804b0e8",
    "timestamp": "1765251435669",  # 对应时间约为 2025-12-09 11:37:15 UTC+8
}
def get_latest_cqcb():
    """
    获取重庆晨报 columnId=7749 的最新一条新闻
    返回: (title, publish_time_str, url, None)
    """
    try:
        resp = requests.get(
            "https://newsapi.cqcb.com/v1/column/list",
            headers=HEADERS,
            params=PARAMS,
            timeout=10
        )
        resp.raise_for_status()
        data = resp.json()

        # 检查结构（参考你提供的 JSON 文件）
        news_list = data.get("data", {}).get("newslist", [])
        if not news_list:
            return None

        latest = news_list[0]["data"]

        title = latest["title"]
        url = latest["targetUrl"]
    

        return title, None, url, None

    except Exception as e:
        print(f"[ERROR] 获取重庆晨报新闻失败: {e}")
        return None
def get_latest_cqcb1():
    """
    获取重庆晨报 columnId=7749 的最新一条新闻
    返回: (title, publish_time_str, url, None)
    """
    try:
        resp = requests.get(
            "https://newsapi.cqcb.com/v1/column/list",
            headers=HEADERS,
            params=PARAMS1,
            timeout=10
        )
        resp.raise_for_status()
        data = resp.json()

        # 检查结构（参考你提供的 JSON 文件）
        news_list = data.get("data", {}).get("newslist", [])
        if not news_list:
            return None

        latest = news_list[0]["data"]

        title = latest["title"]
        url = latest["targetUrl"]
    

        return title, None, url, None

    except Exception as e:
        print(f"[ERROR] 获取重庆晨报新闻失败: {e}")
        return None


if __name__ == "__main__":
    result = get_latest_cqcb1()
    if result:
        title, _, url, _ = result
        print(f"标题: {title}")
        print(f"链接: {url}")
    else:
        print("未获取到重庆晨报文章")