# jiemian_news.py
import requests
from datetime import datetime


def get_latest_jiemian_mirror_news():
    """
    获取界面新闻「镜面」栏目（id=72）的最新一条新闻
    返回: (title, publish_time_str, url, None)
    """
    url = "https://papi.jiemian.com/app/category/index"

    params = {
        "id": "72",
        "page": "1",
        "code_p": "52",
        "code_c": "5201",
        "ngis_emit_pmats": "1765352192",  # 对应时间：2025-12-10 15:36:32 UTC+8
        "ngis": "6a6d9c94c60c08c1da6f49f08dab28d6"
    }

    headers = {
        "User-Agent": "JiemianNews/10.2.6.3 (android; android 13; brand-Redmi-M2012K11AC)",
        "Connection": "Keep-Alive",
        "Accept-Encoding": "gzip",
        "jmNetwork": "WIFI",
        "jmOSVersion": "13",
        "jmResolution": "1080*2276",
        "jmSystemName": "android",
        "jmVersion": "10.2.6.3",
        "uid": "",
        "sid": "",
        "pptid": "",
        "code": "",
        "sct": "",
        "appChannel": "channeloppo",
        "jmUDID": "daf7187f5dea9b3a"
    }

    try:
        resp = requests.get(url, headers=headers, params=params, timeout=10)
        resp.raise_for_status()
        data = resp.json()

        # 检查接口状态
        if data.get("code") != "0":
            print(f"[ERROR] API 返回非成功状态: {data.get('message', 'Unknown error')}")
            return None

        news_list = data.get("result", {}).get("list", [])
        if not news_list:
            return None

        latest = news_list[0]["article"]  # 注意：结构是 list[i].article

        title = latest.get("title", "")
        url = latest.get("m_url", "")

      

        return title, None, url, None

    except Exception as e:
        print(f"[ERROR] 获取界面新闻「镜面」栏目失败: {e}")
        return None


if __name__ == "__main__":
    result = get_latest_jiemian_mirror_news()
    if result:
        title, pub_time, url, _ = result
        print(f"标题: {title}")
        if pub_time:
            print(f"发布时间: {pub_time}")
        print(f"链接: {url}")
    else:
        print("未获取到界面新闻「镜面」栏目文章")