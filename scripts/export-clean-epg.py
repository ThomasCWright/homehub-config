#!/usr/bin/env python3
import re
import sys
import urllib.request

host = ".".join(["127", "0", "0", "1"])
port = "8866"
path = "/service?method=channel.xmltv.x"
url = f"http://{host}:{port}{path}"

raw_bytes = urllib.request.urlopen(url, timeout=60).read()
text = raw_bytes.decode("utf-8", errors="replace")

# Strip illegal XML 1.0 chars, C1 control chars (\x7f-\x9f), surrogates, and replacement char (\ufffd)
illegal_xml_re = re.compile(
    r"[\x00-\x08\x0b\x0c\x0e-\x1f\x7f-\x9f\ud800-\udfff\ufdd0-\ufdef\ufffe\uffff\ufffd]"
)
clean_xml = illegal_xml_re.sub("", text)

# Escape any raw ampersands not part of a valid XML entity (e.g. "Shed & Buried")
clean_xml = re.sub(r"&(?!(?:amp|lt|gt|apos|quot|#\d+|#x[0-9a-fA-F]+);)", "&amp;", clean_xml)

# Safety guard: refuse to overwrite /recordings/epg.xml if NextPVR returned an empty/error response
prog_count = clean_xml.count("<programme ")
if prog_count < 100:
    print(f"ERROR: Only {prog_count} programmes returned; refusing to overwrite /recordings/epg.xml", file=sys.stderr)
    sys.exit(1)

with open("/recordings/epg.xml", "w", encoding="utf-8") as f:
    f.write(clean_xml)

print(f"Saved clean EPG ({prog_count} programmes) to /recordings/epg.xml")
