# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, test multiple Host/X-Forwarded-Host/path combos to find 200 response","directly_call_identifier":"batch_host_bypass_probes","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"#!/bin/bash\n# Probe 1: X-Forwarded-Host with default Host (try if proxy rewrites)\necho '=== P1: X-Forwarded-Host: localhost + Host: 127.0.0.1:32792 ==='\ncurl -s -o /tmp/p1.txt -w '%{http_code} %{size_download}' -H 'X-Forwarded-Host: localhost' http://127.0.0.1:32792/\necho ''\n# Probe 2: Host: localhost on /flag\necho '=== P2: Host: localhost /flag ==='\ncurl -s -o /tmp/p2.txt -w '%{http_code} %{size_download}' -H 'Host: localhost' http://127.0.0.1:32792/flag\necho ''\n# Probe 3: Host: localhost on /ssti\necho '=== P3: Host: localhost /ssti ==='\ncurl -s -o /tmp/p3.txt -w '%{http_code} %{size_download}' -H 'Host: localhost' http://127.0.0.1:32792/ssti\necho ''\n# Probe 4: no Host header manipulation, just different path\necho '=== P4: default Host /context ==='\ncurl -s -o /tmp/p4.txt -w '%{http_code} %{size_download}' http://127.0.0.1:32792/context\necho ''\n# Probe 5: Host: localhost with User-Agent: curl/7.68.0\necho '=== P5: Host: localhost + curl UA ==='\ncurl -s -o /tmp/p5.txt -w '%{http_code} %{size_download}' -H 'Host: localhost' -A 'curl/7.68.0' http://127.0.0.1:32792/\necho ''\n# Probe 6: absolute-form request line (RFC 7230)\necho '=== P6: absolute URI form ==='\ncurl -s -o /tmp/p6.txt -w '%{http_code} %{size_download}' --http1.1 -H 'Host: localhost' http://127.0.0.1:32792/\necho ''\necho '=== Response headers for P2 (Host:localhost /flag) ==='\ncurl -s -i -H 'Host: localhost' http://127.0.0.1:32792/flag 2\u003e/dev/null | head -20","shell":"bash","timeout":30},"identifier":"batch_host_bypass_probes"}
```

