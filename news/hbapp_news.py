# dzwww_haobao_shiping.py
import requests

URL = "https://appnews.dzwww.com/news.php"
PARAMS = {"m": "list", "news_icon": "海报时评"}

HEADERS = {
    "User-Agent": "okhttp/3.12.13",
    "Connection": "Keep-Alive",
    "Accept-Encoding": "gzip",
    "Content-Type": "application/x-www-form-urlencoded",
}

FORM_DATA = {
    "p": "uc1wKiEGMd8YTzDW6JWJIv/BpFjp2lSfxHFymBas7scErEsTYXPG3h0Qy5HJe931CbUDW9aIJXRkQByIKtueAivlo5OFkmKhRPiI5wTGSanDPEX4MEGdPXAv+41JZg+EO3tv2EpTXpbhudMgtCFnz+7l9sG+SHZUAbSPxsM6QuVSRzcucw5znPKyvlVho7YOsCC5+ECM/p5fRCOERHjCDTLthIhrdmGjbEyaQ9piNMG6EA+DIpd92iDQlORctZWv4WRaTJGb29s0WUPKB4ByAyI=",
    "sign": "ox93gDMSh9HW7DD1zq9BePikhOgqx14BGeJyuhocuJ1B+DUfiPRSGnix59oO6oEMUKYCAsLFXAHDNGNPkgi4ozZNuFJsFUrgW+ISeNvUszXShSr+5QaqrnjYxCUnIgLsH5ul0+oUgg7zJUz5Za7/mx0C+tb4Ddpsi9ASKVrrKreyZ7isUqgjxUUpU1peS4Uq+MWAmWMUFTo0fef4PDOe/qQIgPGVx2kertljYlE/W+qwIZpu2YoZgE9t0GFhVOK+vFJPoU2pBXgSV6MUPy+jkz7I6OCFo4I1dHFkoMhA4h/vRj0jLCvaatznEp8//JgTyRKva1dUR4ofpripzNsQO8rgUZOGUIL2DfwdJc57rn3g+LtHVd4tc8Kw6et3PfeAABRtkHQdoKr81G7inHCTQpf1SX1xnXtkFekcml3tGiC5AdpXor7x42n9dZgJcYB5i1+MCYN61vCtdzMuDcUBZ6bNtPJLhimoDKIE1g+ryzq02nP0C0psbJXT/YtoY76Zkau8K5b8UXCMXUxu0uQuHrWDuEPL5xxk59U=",
}

def get_latest_dzwww_sp():
    """返回海报时评最新一条新闻 (title, url)"""
    resp = requests.post(URL, headers=HEADERS, params=PARAMS, data=FORM_DATA, timeout=10)
    print(resp.text)
    resp.raise_for_status()
    data = resp.json()

    item = data["variable"]["list"][0]          # 最新一条
    title = item["title"]
    url =  item["news_content"]["url"]
    return title ,url

if __name__ == "__main__":
    import time
    num=0
    while True:
        time.sleep(1)
        title, url = get_latest_dzwww_sp()
        print(f"标题: {title}")
        print(f"链接: {url}")
        num+=1
        if num==5000:
            break