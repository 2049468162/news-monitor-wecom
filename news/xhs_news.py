import json
import requests
import time
from typing import Optional, Tuple

# ---------- 完全对齐你最新提供的 curl ----------
XINHUA_HEADERS = {
    'User-Agent': 'okhttp/4.9.0',
    'Connection': 'Keep-Alive',
    'Accept-Encoding': 'gzip',
    'Content-Type': 'application/json; charset=UTF-8',  # 最终生效的 Content-Type
    'Device-Net': 'wifi',
    'Device-Access-Id': 'e00a5f15894345ba84a6978459bb3f45251118110608',  # ✅ 新
    'Latitude': '0.0',
    'Timestamp': '1764576784378',
    'Longitude': '0.0',
    'Signature': '7d819cd9164a47582796a12bdc6d14b0b12194c8cb08f8a5ace94cad4894de26',
}

XINHUA_PAYLOAD = {
    "cid": "174",
    "ctype": 1,
    "isPage": True,
    "source": 0,
    "pageNum": 1,
    "pageSize": 15
}

# ✅ URL 更新为 /1102/
XINHUA_URL = 'https://mapi.xinhuaxmt.com/1102/c/youthapi/column/columnnewslist'

def get_xinhua_youth_latest() -> Optional[Tuple[str, str, str, str]]:
    """
    抓取新华社青年频道最新文章
    返回: (标题, 摘要, 链接, 发布时间)
    """
    try:
        resp = requests.post(
            XINHUA_URL,
            headers=XINHUA_HEADERS,
            data=json.dumps(XINHUA_PAYLOAD, separators=(',', ':'), ensure_ascii=False),
            timeout=10,
        )
        resp.raise_for_status()

        data = resp.json()
        news_list = data.get("data", {}).get("newsList", [])
        if not news_list:
            print('[xinhua-youth] 列表为空')
            return None

        news = news_list[0]
        return (
            news.get("topic", "").strip(),
            news.get("digest", "").strip(),
            news.get("detailurl"),
            news.get("publishTimeStr")
        )

    except Exception as e:
        print(f'[xinhua-youth] 抓取失败: {e}')
        return None


def get_xinhua_youth_latest1() -> Optional[Tuple[str, str, str, str]]:
    """
    抓取新华社青年频道最新文章
    返回: (标题, 摘要, 链接, 发布时间)
    """
    try:
        resp = requests.post(
            XINHUA_URL,
            headers=XINHUA_HEADERS,
            data=json.dumps(XINHUA_PAYLOAD, separators=(',', ':'), ensure_ascii=False),
            timeout=10,
        )
        resp.raise_for_status()

        data = resp.json()
        news_list = data.get("data", {}).get("newsList", [])
        if not news_list:
            print('[xinhua-youth] 列表为空')
            return None

        news = news_list[1]
        return (
            news.get("topic", "").strip(),
            news.get("digest", "").strip(),
            news.get("detailurl"),
            news.get("publishTimeStr")
        )

    except Exception as e:
        print(f'[xinhua-youth] 抓取失败: {e}')
        return None


def get_xinhua_youth_latest2() -> Optional[Tuple[str, str, str, str]]:
    """
    抓取新华社青年频道最新文章
    返回: (标题, 摘要, 链接, 发布时间)
    """
    try:
        resp = requests.post(
            XINHUA_URL,
            headers=XINHUA_HEADERS,
            data=json.dumps(XINHUA_PAYLOAD, separators=(',', ':'), ensure_ascii=False),
            timeout=10,
        )
        resp.raise_for_status()

        data = resp.json()
        news_list = data.get("data", {}).get("newsList", [])
        if not news_list:
            print('[xinhua-youth] 列表为空')
            return None

        news = news_list[2]
        return (
            news.get("topic", "").strip(),
            news.get("digest", "").strip(),
            news.get("detailurl"),
            news.get("publishTimeStr")
        )

    except Exception as e:
        print(f'[xinhua-youth] 抓取失败: {e}')
        return None


def get_xinhua_youth_latest3() -> Optional[Tuple[str, str, str, str]]:
    """
    抓取新华社青年频道最新文章
    返回: (标题, 摘要, 链接, 发布时间)
    """
    try:
        resp = requests.post(
            XINHUA_URL,
            headers=XINHUA_HEADERS,
            data=json.dumps(XINHUA_PAYLOAD, separators=(',', ':'), ensure_ascii=False),
            timeout=10,
        )
        resp.raise_for_status()

        data = resp.json()
        news_list = data.get("data", {}).get("newsList", [])
        if not news_list:
            print('[xinhua-youth] 列表为空')
            return None

        news = news_list[3]
        return (
            news.get("topic", "").strip(),
            news.get("digest", "").strip(),
            news.get("detailurl"),
            news.get("publishTimeStr")
        )

    except Exception as e:
        print(f'[xinhua-youth] 抓取失败: {e}')
        return None


def get_xinhua_youth_latest4() -> Optional[Tuple[str, str, str, str]]:
    """
    抓取新华社青年频道最新文章
    返回: (标题, 摘要, 链接, 发布时间)
    """
    try:
        resp = requests.post(
            XINHUA_URL,
            headers=XINHUA_HEADERS,
            data=json.dumps(XINHUA_PAYLOAD, separators=(',', ':'), ensure_ascii=False),
            timeout=10,
        )
        resp.raise_for_status()

        data = resp.json()
        news_list = data.get("data", {}).get("newsList", [])
        if not news_list:
            print('[xinhua-youth] 列表为空')
            return None

        news = news_list[4]
        return (
            news.get("topic", "").strip(),
            news.get("digest", "").strip(),
            news.get("detailurl"),
            news.get("publishTimeStr")
        )

    except Exception as e:
        print(f'[xinhua-youth] 抓取失败: {e}')
        return None




def main():
    result = get_xinhua_youth_latest()
    if result:
        title, desc, url, pub_time = result
        print('✅ 标题:', title)
        print('📝 摘要:', desc)
        print('🔗 链接:', url)
        print('🕒 发布时间:', pub_time)
    else:
        print('❌ 未获取到文章')


if __name__ == '__main__':
    main()