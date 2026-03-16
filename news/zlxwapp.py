# hebnews_search.py
import requests
from datetime import datetime


def get_latest_hebnews_tongju_news():
    """
    搜索河北新闻网（纵览新闻）关键词“同居”的最新一条文章
    返回: (title, publish_time_str, url, None)
    """
    url = "https://zldeployment.hebnews.cn/gateway/news/search"

    headers = {
        "User-Agent": "QLYDPro/3.0.8(Android)",
        "Connection": "Keep-Alive",
        "Accept-Encoding": "gzip",
        "Content-Type": "application/json; charset=UTF-8",
        "state": "xyz",
        "Authorization": "Basic eXpkcy1hcHA6eXpkcy1hcHA=",  # base64("yzds-app:yzds-app")
        "token": "",
        "client_imei": "5adcffd09b10cea3",
        "version": "9.1.0",
        "version_zl": "1.0.0",
        "source": "1",
        "client_type": "1",
        "site": "",
        "getui_token": "ab86774f13223e5af1a603219bf366e4",
        "Coordinates": "114.518783,38.034183",
        "city": "",
        "density": "2.75",
        "simOperatorName": "UnKnow",
        "networkType": "4G",
        "appPackage": "cn.hebnews.zonglan",
        "appVer": "3.0.8",
        "osVersion": "13",
        "androidId": "5adcffd09b10cea3",
        "deviceId": "5adcffd09b10cea3",
        "deviceImei": "",
        "deviceOaid": "5adcffd09b10cea3",
        "deviceUa": "Mozilla/5.0 (Linux; Android 13; M2012K11AC Build/TKQ1.221114.001; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/116.0.0.0 Mobile Safari/537.36",
        "canary": ""
    }

    json_data = {
        "keyword": "纵览快评",
        "pageno": 1,
        "pagesize": 10
    }

    try:
        resp = requests.post(url, headers=headers, json=json_data, timeout=10)
        resp.raise_for_status()
        data = resp.json()

        # 假设成功时 code == 200（常见）
        if data.get("code") not in [200, "200", "0", 0]:
            print(f"[ERROR] API 返回非成功状态: {data}")
            return None

        # 尝试多种可能的列表路径
        news_list = data.get("data", {}).get("records", [])
        

        if not news_list:
            return None

        latest = news_list[0]

        title = latest.get("newstitle", "")
        newsid = latest.get("newsid", "")
        preurl = "https://zldeployment.hebnews.cn/gateway/news/commennews_content.do"
        prejson_data = {
        "token": "",
        "newsid": newsid,
        # "request_id": request_id,
        "cityId": "135"
        }
        resp = requests.post(preurl, headers=headers, json=prejson_data, timeout=10)
        resp.raise_for_status()
        data = resp.json()
        test = data.get("data", {})


        url = test.get("share_url", "")

      
        return title, None, url, None

    except Exception as e:
        print(f"[ERROR] 搜索河北新闻网“同居”失败: {e}")
        return None


if __name__ == "__main__":
    result = get_latest_hebnews_tongju_news()
    if result:
        title, pub_time, url, _ = result
        print(f"标题: {title}")
        if pub_time:
            print(f"发布时间: {pub_time}")
        print(f"链接: {url}")
    else:
        print("未获取到河北新闻网关于“同居”的文章")