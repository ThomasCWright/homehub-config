#!/usr/bin/env python3
import re, urllib.request

host = "127.0.0.1"
port = "8866"
path = "/service?method=channel.xmltv.x"
url = f"http://{host}:{port}{path}"

raw_xml = urllib.request.urlopen(url).read().decode("utf-8", errors="replace")

# Strip illegal XML 1.0 control characters (including Char 25)
clean_xml = re.sub(r"[\x00-\x08\x0b\x0c\x0e-\x1f\x7f-\x84\x86-\x9f]", "", raw_xml)

with open("/recordings/epg.xml", "w", encoding="utf-8") as f:
    f.write(clean_xml)

print("Saved clean EPG to /recordings/epg.xml")
