# bandao_news.py
import requests
from datetime import datetime


def get_latest_bandao_reporter_news():
    """
    获取半岛新闻记者 reportersId=361647708014120960 发布的最新一条新闻
    返回: (title, publish_time_str, url, None)
    """
    url = "https://bandaoapi.bandaoapp.com/bandaoCircleController/getReportersSendNews"

    headers = {
        "User-Agent": "okhttp/4.2.0",
        "Connection": "Keep-Alive",
        "Accept-Encoding": "gzip",
        "Content-Type": "application/json; charset=utf-8",
        "token": "",  # 空 token
    }

    json_data = {
        "deviceType": "Android",
        "screenWidth": 1080,
        "screenHeight": 2276,
        "sign": "da23e13981128df74ab896647ff9e0eb",
        "pageSize": "20",
        "reportersId": "361647708014120960",
        "deviceId": "dfb47792-d3f3-4557-8b34-dd0034995482",
        "versionCode": "825",
        "osVersion": "13",
        "devcieModel": "M2012K11AC",  # 注意：原 curl 拼写是 devcieModel（少了个 'e'），保留原样
        "channelName": "xiaomi",
        "time": "1765349533",  # 对应时间：2025-12-10 14:52:13 UTC+8
        "page": "1"
    }

    try:
        resp = requests.post(url, headers=headers, json=json_data, timeout=10)
        resp.raise_for_status()
        data = resp.json()

        # 根据常见结构判断（若实际结构不同，请提供响应示例）
        # 假设成功时 code=200 或类似
        if data.get("code") != 200:
            print(f"[ERROR] API 返回非成功状态: {data}")
            return None

        news_list = data.get("result", [])
        if not news_list:
            return None

        latest = news_list[0]

        title = latest.get("title", "") 
        url = latest.get("share_url", "") 

     
        return title, None, url, None

    except Exception as e:
        print(f"[ERROR] 获取半岛新闻记者新闻失败: {e}")
        return None

def get_latest_bandao_reporter_news1():
    """
    获取半岛新闻记者 reportersId=34505 发布的最新一条新闻
    返回: (title, publish_time_str, url, None)
    """
    url = "https://bandaoapi.bandaoapp.com/bandaoCircleController/getReportersSendNews"

    headers = {
        "User-Agent": "okhttp/4.2.0",
        "Connection": "Keep-Alive",
        "Accept-Encoding": "gzip",
        "Content-Type": "application/json; charset=utf-8",
        "token": "",  # 空 token
    }

    json_data = {
        "deviceType": "Android",
        "screenWidth": 1080,
        "screenHeight": 2276,
        "sign": "2e1c64577beb09a66ce16b44a680563d",
        "pageSize": "20",
        "reportersId": "34505",  # 注意：这次是字符串 "34505"
        "deviceId": "dfb47792-d3f3-4557-8b34-dd0034995482",
        "versionCode": "825",
        "osVersion": "13",
        "devcieModel": "M2012K11AC",  # 原始拼写错误，保留
        "channelName": "xiaomi",
        "time": "1765350325",  # Unix 秒时间戳 → 2025-12-10 15:05:25 UTC+8
        "page": "1"
    }

    try:
        resp = requests.post(url, headers=headers, json=json_data, timeout=10)
        resp.raise_for_status()
        data = resp.json()

        # 根据你之前提供的错误响应（code=400），推测成功时 code 应为 200
        if data.get("code") != 200:
            print(f"[ERROR] API 返回非成功状态: {data}")
            return None

        # 提取新闻列表（根据常见命名猜测）
        news_list = data.get("result", []) or data.get("data", {}).get("list", [])
        if not news_list:
            return None

        latest = news_list[0]

        # 提取标题（尝试多个可能字段）
        title = latest.get("title")


        # 提取链接（尝试 shareUrl、newsUrl、url、targetUrl 等）
        url = latest.get("share_url")


        return title, None, url, None

    except Exception as e:
        print(f"[ERROR] 获取半岛新闻记者新闻失败: {e}")
        return None
def get_latest_bandao_shiping_news2():
    """
    搜索半岛新闻关键词“半岛时评”的最新文章
    返回: (title, publish_time_str, url, None)
    """
    url = "https://bandaoapi.bandaoapp.com/news/selectNews"

    headers = {
        "User-Agent": "okhttp/4.2.0",
        "Connection": "Keep-Alive",
        "Accept-Encoding": "gzip",
        "Content-Type": "application/json; charset=utf-8",
        "token": ""
    }

    json_data = {
        "deviceType": "Android",
        "screenWidth": 1080,
        "osVersion": "13",
        "screenHeight": 2276,
        "devcieModel": "M2012K11AC",
        "sign": "252f1fdc582517db6053545356cf10b9",  # 复用你的有效签名
        "channelName": "xiaomi",
        "time": "1765521608",                        # 2025-12-12 15:40:08
        "page": "1",
        "keyword": "半岛时评",
        "deviceId": "dfb47792-d3f3-4557-8b34-dd0034995482",
        "versionCode": "825"
    }

    try:
        resp = requests.post(url, headers=headers, json=json_data, timeout=10)
        resp.raise_for_status()
        data = resp.json()

        # 判断成功状态（常见 code=200, 0, "200"）
        if data.get("code") not in [200, 0, "200", "0"]:
            print(f"[ERROR] API 返回失败: {data.get('msg', 'Unknown error')}")
            return None

        news_list = data.get("result", [])
        

        if not news_list:
            return None

        latest = news_list[0]

        title = latest.get("title", "") or latest.get("newsTitle", "")
        url =  latest.get("share_url", "")


       

        return title, None, url, None

    except Exception as e:
        print(f"[ERROR] 获取半岛新闻「半岛时评」失败: {e}")
        return Non
if __name__ == "__main__":
    result = get_latest_bandao_shiping_news2()
    if result:
        title, pub_time, url, _ = result
        print(f"标题: {title}")
        if pub_time:
            print(f"发布时间: {pub_time}")
        print(f"链接: {url}")
    else:
        print("未获取到半岛新闻记者文章")