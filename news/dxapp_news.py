# hntv_dxxw_1937433278649556994.py
import requests

URL = "https://pubmod.hntv.tv/mobile/cms/articles"
PARAMS = {
    "pageNo": 1,
    "pageSize": 6,
    "channelId": "1937433278649556994",
}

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

def get_latest_hntv():
    """返回河南广电指定频道最新一条新闻 (title, url)"""
    resp = requests.get(URL, headers=HEADERS, params=PARAMS, timeout=10)
    resp.raise_for_status()
    data = resp.json()

    item = data["result"]["content"][0]  # 最新一条
    title = item["title"]
    url = item["shareUrl"]
    return title,None, url,None

if __name__ == "__main__":
    title, url = get_latest_hntv()
    print(f"标题: {title}")
    print(f"链接: {url}")