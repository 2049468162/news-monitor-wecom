# bdxh_news.py  新增/替换函数即可
import re, json, requests

def get_baidu_dynamic():
    """
    爬取百度作者主页最新一条动态
    返回 (content, publish_time, dynamic_id)
    """
    url = ("https://mbd.baidu.com/webpage"
           "?tab=main"
           "&num=10"
           "&uk=oNSw98gLRutvF-4v-Fiu3w"
           "&source=pc"
           "&type=newhome"
           "&action=dynamic"
           "&format=jsonp"
           "&otherext=h5_20251119171008"
           "&Tenger-Mhor=3338852448"
           "&callback=__jsonp01764042518526")

    headers = {
        "Accept": "*/*",
        "Accept-Language": "en-US,en;q=0.9",
        "Connection": "keep-alive",
        "Referer": "https://author.baidu.com/",
        "Sec-Fetch-Dest": "script",
        "Sec-Fetch-Mode": "no-cors",
        "Sec-Fetch-Site": "same-site",
        "User-Agent": ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) "
                       "AppleWebKit/537.36 (KHTML, like Gecko) "
                       "Chrome/142.0.0.0 Safari/537.36"),
        "sec-ch-ua": '"Chromium";v="142", "Google Chrome";v="142", "Not_A Brand";v="99"',
        "sec-ch-ua-mobile": "?0",
        "sec-ch-ua-platform": '"Windows"',
    }

    # 把 curl 里的 Cookie 整段字符串直接丢进来
    cookie_str = (
        "BAIDUID=20FCFB33F30463ADDD2A7CB7CBE81ED6:FG=1; "
        "BAIDUID_BFESS=20FCFB33F30463ADDD2A7CB7CBE81ED6:FG=1; "
        "Hmery-Time=3338852448; "
        "ab_sr=1.0.1_NWE5OGMyYzBmZGZmODAwMmIxNTE4OWQ4N2YxZDliYTlhNDIzZDU0MTQwOGIwMDVmNDIwYmZmMDQzZDU1NjhjZmU3NmI2MjBmNGU5MWQ5NTExYTkzY2VhNTE1YzA1MWZjZjYwZDgwMWQ3NGRlNzRkMjZiMTE5ODUzZDAzZDk3N2I5OTJhZDIwYWUwZTcyZmMxNTMwMDljYTBhYmZhMTEyNw==; "
        "ppfuid=FOCoIC3q5fKa8fgJnwzbE67EJ49BGJeplOzf+4l4EOvDuu2RXBRv6R3A1AZMa49I27C0gDDLrJyxcIIeAeEhD8JYsoLTpBiaCXhLqvzbzmvy3SeAW17tKgNq/Xx+RgOdb8TWCFe62MVrDTY6lMf2GrfqL8c87KLF2qFER3obJGnsqkZri/4OJbm7r4CyJIowGEimjy3MrXEpSuItnI4KD7Ao3ex4wiCNE9C6G2kU9MwdNLlJM2LGz8Kr5leH8gvgtS256bD92FBjJJswhDqhmAwOj0D7V9Fosz5XirWhTWHh9EHAWDOg2T1ejpq0s2eFy9ar/j566XqWDobGoNNfmfpaEhZpob9le2b5QIEdiQcF+6iOKqU/r67N8lf+wxW6FCMUN0p4SXVVUMsKNJv2Twf3kvwvNr6RI6q3unUwuiQt6cYpWyqHjM9ohi141qpDzkWOdjFiy1eD/0R8HcRWYlNwh+8Tcxj3F1xiQ6fFGkOp+HBavJhpxl858h16cMtKQmxzisHOxsE/KMoDNYYE7ucLE22Bi0Ojbor7y6SXfVj7+B4iuZO+f7FUDWABtt/WWQqHKVfXMaw5WUmKnfSR5wwQa+N01amx6X+p+x97kkGmoNOSwxWgGvuezNFuiJQdt51yrWaL9Re9fZveXFsIu/gzGjL50VLcWv2NICayyI8BE9m62pdBPySuv4pVqQ9Sl1uTC//wIcO7QL9nm+0N6JgtCkSAWOZCh7Lr0XP6QztjlyD3bkwYJ4FTiNanaDaDBDMZU4v6J0UFPGwZ9odBc5oxnIN5l3XI3C1+umI0ZD2ycJLKBgaJ2tRA5rjAblYxSGk66HDxtjKMU4HPNa0dtv9tmNi5OLf3trbXvvpFbLWEB8hf4s5ieWYkugh95AkbJXzxzBwzWy+n7NUONSlz60wBTW7URXLrnv697igYJyMMkVOZeO+ShI9eSAvIxOwdzAmYJwX0WUi1A9DkL2YbdUfzFHI3TbLCuJ/E/wgXXQcFMnIt92y0S8bblHoln5tXfm9p0alEyujapoTy77HzDRl2OXMO7f5ab1EyyDmWVeCEp1MKNO11EUQaNfMvL8OSWC4tsD7OexIfwwCxrv7dk8Sw0WJykuUXh+D6WR/osQsGMhW1Blc7xH+W+QTuzEXBnWBqDRlBh76FBhFXrhjb3m9OczkfZB9Ra9U+2Jfvv5je5+aDD0zrjfN94iszJdb8QJPhTGb+nx4vPsw58/SvitdPuDjnONoSfY4ahdr4AYTFI3k2W0ub6By4/tI1VCXJ"
    )
    cookies = {kv.split('=', 1)[0]: kv.split('=', 1)[1] for kv in cookie_str.strip().split('; ')}

    # 发请求
    r = requests.get(url, headers=headers, cookies=cookies, timeout=10)
    r.raise_for_status()

    # 去 JSONP 外壳
    jsonp = r.text.strip()
    json_str = re.sub(r'^\w+\(|\);?$', '', jsonp)
    data = json.loads(json_str)

    # 解析最新一条
    if not data.get('data', {}).get('list'):
        return None, None, None
    latest = data['data']['list'][0]
    content = latest.get('content', '').strip()
    publish_time = latest.get('publish_time', '')
    dynamic_id = latest.get('dynamic_id', '')
    return content, publish_time, dynamic_id


# 本地测试
if __name__ == "__main__":
    content, pt, did = get_baidu_dynamic()
    if content is None:
        print("百度动态：作者今天还没发动态~")
    else:
        print("内容:", content)
        print("发布时间:", pt)
        print("动态ID:", did)