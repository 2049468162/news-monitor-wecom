import hmac, hashlib, time

def sign(payload, key, timestamp, dev_id, net, lon, lat, token=''):
    raw = (f'Key={key}&Timestamp={timestamp}&DeviceAccessId={dev_id}'
           f'&DeviceNet={net}&Longitude={lon}&Latitude={lat}'
           f'&Token={token}&Request={payload}')
    return hmac.new(key.encode(), raw.encode(), hashlib.sha256).hexdigest()

timestamp = int(time.time() * 1000)          # 毫秒
signature = sign(json_body, strP, timestamp,
                 device_access_id, 'wifi', lon, lat, token)