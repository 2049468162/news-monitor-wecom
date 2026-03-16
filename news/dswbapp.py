# nd_news.py
import requests
from datetime import datetime


def get_latest_nandu_news():
    """
    获取南方都市报 (uid=1812) 的最新一条新闻
    返回: (title, publish_time_str, url, None)
    """
    url = "https://api-ndapp.oeeee.com/friends.php?m=Zone&a=SpaceDoclist&uid=1812&type=doc"

    headers = {
        "User-Agent": "Mozilla/5.0 (Linux; Android 13; M2012K11AC Build/TKQ1.221114.001; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/116.0.0.0 Mobile Safari/537.36",
        "Connection": "Keep-Alive",
        "Accept-Encoding": "gzip",
        "Content-Type": "application/x-www-form-urlencoded",
        "Nvideo-Device-Type": "app",
        "platform": "YW5kcm9pZA==",      # base64("android")
        "version": "MTEuNC4w",           # base64("11.4.0")
        "deviceId": "ZGUyNGY5ZWUxMGI2Nzc4MQ==",
    }

    # 构造表单数据（注意空值字段如 pageversion、token）
    form_data = {
        "city": "广州",
        "page": "1",
        "pageversion": "",               # --data-urlencode 'pageversion' → 空值
        "pictheme": "0",
        "is_downturn": "1",
        "packageName": "com.nandu",
        "appName": "南方都市报",
        "appVersion": "11.4.0",
        "networkStatus": "WIFI",
        "networkProvider": "unknown",
        "OS": "os_android",
        "osVersion": "13",
        "imeio": "aTkd/2gzMJAsUDHK49uSmw==",
        "userAgent": "Mozilla/5.0 (Linux; Android 13; M2012K11AC Build/TKQ1.221114.001; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/116.0.0.0 Mobile Safari/537.36",
        "adFlag": "VMaker",
        "token": "",                     # --data-urlencode 'token' → 空值
        "version": "11.4.0",
        "build": "release",
        "platform": "android",
        "vchannel": "xiaomi",
        "pushId": "e95468fca86bee85b327c4ed69131198",
        "pushSrc": "getui",
    }

    try:
        resp = requests.post(url, headers=headers, data=form_data, timeout=10)
        resp.raise_for_status()
        data = resp.json()

        # 检查接口是否成功（参考你提供的 friends.php 内容）
        if data.get("errcode") != 0:
            print(f"[ERROR] API 返回错误: {data.get('errmsg', 'Unknown error')}")
            return None

        news_list = data.get("data", [])
        if not news_list:
            return None

        latest = news_list[0]

        title = latest.get("title", "")
        url = latest.get("url", "")

    
       

        return title, None, url, None

    except Exception as e:
        print(f"[ERROR] 获取南方都市报新闻失败: {e}")
        return None


if __name__ == "__main__":
    result = get_latest_nandu_news()
    if result:
        title, pub_time, url, _ = result
        print(f"标题: {title}")
        if pub_time:
            print(f"发布时间: {pub_time}")
        print(f"链接: {url}")
    else:
        print("未获取到南方都市报文章")