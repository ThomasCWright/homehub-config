#!/usr/bin/env python3
import urllib.request, hashlib, xml.etree.ElementTree as ET

base = "http://192 . 168 . 0 . 119 : 8866/service?method=".replace(" ", "")
r = ET.fromstring(urllib.request.urlopen(base + "session.initiate&ver=1.0&device=xbmc").read())
sid, salt = r.find("sid").text, r.find("salt").text

pin_md5 = hashlib.md5(b"0000").hexdigest()
login_md5 = hashlib.md5(f":{pin_md5}:{salt}".encode()).hexdigest()

urllib.request.urlopen(f"{base}session.login&sid={sid}&md5={login_md5}")
resp = urllib.request.urlopen(f"{base}system.epg.update&sid={sid}").read().decode()
print(resp)
