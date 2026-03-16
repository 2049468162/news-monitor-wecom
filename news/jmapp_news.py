# ctdsb_jm5817.py
import requests
import hashlib, time
def gen_token(did: str, ts: str = None) -> str:
    if ts is None:
        ts = str(int(time.time() * 1000))          # 13 位毫秒
    md5_1 = hashlib.md5(f"hbrb-app-amc${ts}".encode()).hexdigest()
    token = hashlib.md5(f"{did}${md5_1}${ts}".encode()).hexdigest()
    return token

URL = "https://yth.ctdsb.net/amc/client/listSpecialContentsByContentClassifyId"
PARAMS = {
    "contentClassifyId": 5817,
    "currentPage": 0,
    "pageSize": 20,
}



def get_latest_ctdsb():
    ts = str(int(time.time() * 1000))
    token = gen_token("1fcd566c051246ae889fa56e500f5dcd", ts)
    HEADERS = {
    "User-Agent": "Dalvik/2.1.0 (Linux; U; Android 13; M2012K11AC Build/TKQ1.221114.001)",
    "Connection": "Keep-Alive",
    "Accept-Encoding": "gzip",
    "requestTime": ts,
    "deviceId": "1fcd566c051246ae889fa56e500f5dcd",
    "token": token,
}
    """返回极目新闻 5817 专栏最新一条新闻 (title, url)"""
    resp = requests.get(URL, headers=HEADERS, params=PARAMS, timeout=10)
    resp.raise_for_status()
    data = resp.json()

    # 第一层 data 是 list，最新一条在索引 0
    item = data["data"]["list"][0]
    title = item["title"]
    url = item["shareUrl"] or item["url"]
    return title,None, url,None

if __name__ == "__main__":
    import time
    for i in range(10):
        a=time.time()
        title,_, url,_ = get_latest_ctdsb()
        print(f"标题: {title}")
        print(f"链接: {url}")
        b=time.time()
        print(f"APP极目新闻{b-a}s")