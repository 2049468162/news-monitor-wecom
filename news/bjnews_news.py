# bjnews_column_502.py
import requests

URL = "https://api.bjnews.com.cn/api/v101/news/column_news.php"
PARAMS = {
    "page": 1,
    "column_id": 502,
    "time": 1763359959,
    "sign": "e7e606d1f5ca35787e34535c35861379",
}
PARAMSSL = {
    "page": 1,
    "column_id": 501,
    "time": 1763359959,
    "sign": "e7e606d1f5ca35787e34535c35861379",
}
PARAMS1 = {
    "page": 1,
    "column_id": 503,
    "time": 1763359959,
    "sign": "e7e606d1f5ca35787e34535c35861379",
}
HEADERS = {
    "User-Agent": "TheBeijingNewsApp/5.5.0 (Android 13; Redmi M2012K11AC)",
    "Connection": "Keep-Alive",
    "Accept-Encoding": "gzip",
    "url_name": "base",
    "x-client-id": "bdf0f2e7e3069ac4",
    "version": "v219",
    "channel": "bjnews_app",
}

def get_latest_column_502():
    """返回新京报栏目 502 最新一条新闻 (title, url)"""
    resp = requests.get(URL, headers=HEADERS, params=PARAMS, timeout=10)
    resp.raise_for_status()
    data = resp.json()

    # 第一层 data 是 list，最新一条在索引 0
    item = data["data"][0]["row"]
    title = item["title"]
    url = "https://www.bjnews.com.cn/detail/"+item["uuid"]+".html"
    return title,None, url,None
def get_latest_column_501():
    """返回新京报栏目 502 最新一条新闻 (title, url)"""
    resp = requests.get(URL, headers=HEADERS, params=PARAMSSL, timeout=10)
    resp.raise_for_status()
    data = resp.json()

    # 第一层 data 是 list，最新一条在索引 0
    item = data["data"][0]["row"]
    title = item["title"]
    url = "https://www.bjnews.com.cn/detail/"+item["uuid"]+".html"
    return title,None, url,None
def get_latest_column_503():
    """返回新京报栏目 502 最新一条新闻 (title, url)"""
    resp = requests.get(URL, headers=HEADERS, params=PARAMS1, timeout=10)
    resp.raise_for_status()
    data = resp.json()

    # 第一层 data 是 list，最新一条在索引 0
    item = data["data"][0]["row"]
    title = item["title"]
    url = "https://www.bjnews.com.cn/detail/"+item["uuid"]+".html"
    return title,None, url,None


if __name__ == "__main__":
    import time
    a=time.time()
    title,_,url,_ = get_latest_column_503()
    print(f"标题: {title}")
    print(f"链接: {url}")
    b=time.time()
    print(f"请求花的时间{b-a}s")