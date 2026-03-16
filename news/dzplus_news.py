    # dzplus_468.py
import requests
from datetime import datetime

# 接口
URL = "https://api.dzplus.dzng.com/gateway/news/api/queryNewsListByColumn"

# 把 curl 里的 Header 搬过来
HEADERS = {
    "User-Agent": "Dart/3.6 (dart:io)",
    "Accept-Encoding": "gzip",
    "Content-Type": "application/json",
    "source": "1",
    "device-imei": "1ca4b7aabf043105",
    "city": "6LS16Ziz5biC",
    "version": "10.0.1",
    "getui-token": "",
    "client-type": "2",
    "client-imei": "1ca4b7aabf043105",
    "Cookie": "HWWAFSESID=3f52c9dbe0cec12dd4; HWWAFSESTIME=1756964468950",
}

# 固定请求体
PAYLOAD = {
    "columnId": "468",
    "pageNo": 1,
    "pageSize": 20,
}
PAYLOAD1 = {
    "columnId": "470",
    "pageNo": 1,
    "pageSize": 20,
}

def get_latest_dzplus():
    """返回佛山Plus 468 栏目最新一条 dict"""
    resp = requests.post(URL, headers=HEADERS, json=PAYLOAD, timeout=10)
    resp.raise_for_status()

    data = resp.json()
    # 接口返回 data.list，最新一条在 index 0
    item = data["data"][0]

    title = item["title"]
    url = "https://dz.dzng.com/general/0/"+item["newsId"]


    return title, None, url, None

def get_latest_dzplus1():
    """返回佛山Plus 468 栏目最新一条 dict"""
    resp = requests.post(URL, headers=HEADERS, json=PAYLOAD1, timeout=10)
    resp.raise_for_status()

    data = resp.json()
    # 接口返回 data.list，最新一条在 index 0
    item = data["data"][0]

    title = item["title"]
    url = "https://dz.dzng.com/general/0/"+item["newsId"]


    return title, None, url, None

if __name__ == "__main__":
    result = get_latest_dzplus()
    if result:
        title, _, url, pub_time = result
        print(f"标题: {title}")
        print(f"链接: {url}")
    
    else:
        print("未获取到文章")

    result1 = get_latest_dzplus1()
    if result1:
        title, _, url, pub_time = result1
        print(f"标题: {title}")
        print(f"链接: {url}")
    else:
        print("未获取到文章")