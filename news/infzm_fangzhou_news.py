# infzm_fangzhou_news.py
import requests


def get_latest_infzm_fangzhou_news():
    """
    获取南方周末「方舟评论」栏目（term_id=114）的最新一篇文章
    返回: (title, publish_time_str, url, None)
    """
    url = "https://api.infzm.com/mobile/terms/list"

    params = {
        "format": "json",
        "machine_id": "51811175c94652ed",
        "term_id": "114",
        "version": "9.1.6",
        "platform": "android",
        "operator": "operator",
        "network": "wifi",
        "system_version": "13",
        "limit": "20",
        "model": "M2012K11AC",
        "page": "1",
        "device": "Redmi"
    }

    headers = {
        "User-Agent": "Android_iread_9.1.6",
        "Connection": "Keep-Alive",
        "Accept-Encoding": "gzip",
        "Content-Length": "0",
        "Cookie2": "$Version=1",
        "user-id": "",
        "Cookie": "acw_tc=ac11000117654382468942218ef03d4111538240c15b0617570708c2445dbe"
    }

    try:
        resp = requests.get(url, headers=headers, params=params, timeout=10)
        resp.raise_for_status()
        data = resp.json()

        if data.get("code") != 200:
            print(f"[ERROR] API 返回非成功状态: {data}")
            return None

        news_list = data.get("data", {}).get("list", [])
        if not news_list:
            return None

        latest = news_list[0]["target"]

        title = latest.get("subject", "")
  

        # 优先使用 sns_share.url，其次构造 URL
        url = (
            latest.get("sns_share", {}).get("url", "")
            or f"https://www.infzm.com/content/{latest.get('id', '')}"
        )

        return title, None, url, None

    except Exception as e:
        print(f"[ERROR] 获取南方周末「方舟评论」失败: {e}")
        return None
def get_latest_infzm_fangzhou_news1():
    """
    获取南方周末「方舟评论」栏目（term_id=114）的最新一篇文章
    返回: (title, publish_time_str, url, None)
    """
    url = "https://api.infzm.com/mobile/terms/list"

    params = {
        "format": "json",
        "machine_id": "51811175c94652ed",
        "term_id": "117",
        "version": "9.1.6",
        "platform": "android",
        "operator": "operator",
        "network": "wifi",
        "system_version": "13",
        "limit": "20",
        "model": "M2012K11AC",
        "page": "1",
        "device": "Redmi"
    }

    headers = {
        "User-Agent": "Android_iread_9.1.6",
        "Connection": "Keep-Alive",
        "Accept-Encoding": "gzip",
        "Content-Length": "0",
        "Cookie2": "$Version=1",
        "user-id": "",
        "Cookie": "acw_tc=ac11000117654382468942218ef03d4111538240c15b0617570708c2445dbe"
    }

    try:
        resp = requests.get(url, headers=headers, params=params, timeout=10)
        resp.raise_for_status()
        data = resp.json()

        if data.get("code") != 200:
            print(f"[ERROR] API 返回非成功状态: {data}")
            return None

        news_list = data.get("data", {}).get("list", [])
        if not news_list:
            return None

        latest = news_list[0]["target"]

        title = latest.get("subject", "")
  

        # 优先使用 sns_share.url，其次构造 URL
        url = (
            latest.get("sns_share", {}).get("url", "")
            or f"https://www.infzm.com/content/{latest.get('id', '')}"
        )

        return title, None, url, None

    except Exception as e:
        print(f"[ERROR] 获取南方周末「方舟评论」失败: {e}")
        return None

def get_latest_infzm_fangzhou_news2():
    """
    获取南方周末「方舟评论」栏目（term_id=114）的最新一篇文章
    返回: (title, publish_time_str, url, None)
    """
    url = "https://api.infzm.com/mobile/terms/list"

    params = {
        "format": "json",
        "machine_id": "51811175c94652ed",
        "term_id": "104",
        "version": "9.1.6",
        "platform": "android",
        "operator": "operator",
        "network": "wifi",
        "system_version": "13",
        "limit": "20",
        "model": "M2012K11AC",
        "page": "1",
        "device": "Redmi"
    }

    headers = {
        "User-Agent": "Android_iread_9.1.6",
        "Connection": "Keep-Alive",
        "Accept-Encoding": "gzip",
        "Content-Length": "0",
        "Cookie2": "$Version=1",
        "user-id": "",
        "Cookie": "acw_tc=ac11000117654382468942218ef03d4111538240c15b0617570708c2445dbe"
    }

    try:
        resp = requests.get(url, headers=headers, params=params, timeout=10)
        resp.raise_for_status()
        data = resp.json()

        if data.get("code") != 200:
            print(f"[ERROR] API 返回非成功状态: {data}")
            return None

        news_list = data.get("data", {}).get("list", [])
        if not news_list:
            return None

        latest = news_list[0]["target"]

        title = latest.get("subject", "")
  

        # 优先使用 sns_share.url，其次构造 URL
        url = (
            latest.get("sns_share", {}).get("url", "")
            or f"https://www.infzm.com/content/{latest.get('id', '')}"
        )

        return title, None, url, None

    except Exception as e:
        print(f"[ERROR] 获取南方周末「方舟评论」失败: {e}")
        return None

def get_latest_infzm_fangzhou_news3():
    """
    获取南方周末「方舟评论」栏目（term_id=114）的最新一篇文章
    返回: (title, publish_time_str, url, None)
    """
    url = "https://api.infzm.com/mobile/terms/list"

    params = {
        "format": "json",
        "machine_id": "51811175c94652ed",
        "term_id": "100",
        "version": "9.1.6",
        "platform": "android",
        "operator": "operator",
        "network": "wifi",
        "system_version": "13",
        "limit": "20",
        "model": "M2012K11AC",
        "page": "1",
        "device": "Redmi"
    }

    headers = {
        "User-Agent": "Android_iread_9.1.6",
        "Connection": "Keep-Alive",
        "Accept-Encoding": "gzip",
        "Content-Length": "0",
        "Cookie2": "$Version=1",
        "user-id": "",
        "Cookie": "acw_tc=ac11000117654382468942218ef03d4111538240c15b0617570708c2445dbe"
    }

    try:
        resp = requests.get(url, headers=headers, params=params, timeout=10)
        resp.raise_for_status()
        data = resp.json()

        if data.get("code") != 200:
            print(f"[ERROR] API 返回非成功状态: {data}")
            return None

        news_list = data.get("data", {}).get("list", [])
        if not news_list:
            return None

        latest = news_list[0]["target"]

        title = latest.get("subject", "")
  

        # 优先使用 sns_share.url，其次构造 URL
        url = (
            latest.get("sns_share", {}).get("url", "")
            or f"https://www.infzm.com/content/{latest.get('id', '')}"
        )

        return title, None, url, None

    except Exception as e:
        print(f"[ERROR] 获取南方周末「方舟评论」失败: {e}")
        return None


def get_latest_infzm_fangzhou_news4():
    """
    获取南方周末「方舟评论」栏目（term_id=114）的最新一篇文章
    返回: (title, publish_time_str, url, None)
    """
    url = "https://api.infzm.com/mobile/terms/list"

    params = {
        "format": "json",
        "machine_id": "51811175c94652ed",
        "term_id": "107",
        "version": "9.1.6",
        "platform": "android",
        "operator": "operator",
        "network": "wifi",
        "system_version": "13",
        "limit": "20",
        "model": "M2012K11AC",
        "page": "1",
        "device": "Redmi"
    }

    headers = {
        "User-Agent": "Android_iread_9.1.6",
        "Connection": "Keep-Alive",
        "Accept-Encoding": "gzip",
        "Content-Length": "0",
        "Cookie2": "$Version=1",
        "user-id": "",
        "Cookie": "acw_tc=ac11000117654382468942218ef03d4111538240c15b0617570708c2445dbe"
    }

    try:
        resp = requests.get(url, headers=headers, params=params, timeout=10)
        resp.raise_for_status()
        data = resp.json()

        if data.get("code") != 200:
            print(f"[ERROR] API 返回非成功状态: {data}")
            return None

        news_list = data.get("data", {}).get("list", [])
        if not news_list:
            return None

        latest = news_list[1]["target"]

        title = latest.get("subject", "")
  

        # 优先使用 sns_share.url，其次构造 URL
        url = (
            latest.get("sns_share", {}).get("url", "")
            or f"https://www.infzm.com/content/{latest.get('id', '')}"
        )

        return title, None, url, None

    except Exception as e:
        print(f"[ERROR] 获取南方周末「方舟评论」失败: {e}")
        return None

if __name__ == "__main__":
    result = get_latest_infzm_fangzhou_news4()
    if result:
        title, pub_time, url, _ = result
        print(f"标题: {title}")
        if pub_time:
            print(f"发布时间: {pub_time}")
        print(f"链接: {url}")
    else:
        print("未获取到南方周末「方舟评论」文章")