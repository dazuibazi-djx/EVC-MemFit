# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"J=/tmp/pp_3.txt; B=http://127.0.0.1:32823\nfor w in app gallery item art render template gen dynamic main script data objects artworks list user profile settings admin api debug config media assets js index home; do\n  c1=$(curl -s -b $J -o /dev/null -w '%{http_code}' \"$B/$w.js\")\n  c2=$(curl -s -b $J -o /dev/null -w '%{http_code}' \"$B/$w/js\")\n  c3=$(curl -s -b $J -o /dev/null -w '%{http_code}' \"$B/accounts/$w.js\")\n  [ \"$c1$с2$c3\" != \"404404404\" ] \u0026\u0026 echo \"$w: $c1 $c2 $c3\"\ndone\necho fuzz-done"},"identifier":"fuzz_js_endpoints"}
```

