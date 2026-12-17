# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"J=/tmp/pp_3.txt; B=http://127.0.0.1:32823\nenc(){ python3 -c \"import urllib.parse,sys; print(urllib.parse.quote(sys.argv[1],safe=''))\" \"$1\"; }\nfor f in '{% if 1 %}x' '{{ x' '{% bogus %}x' '{{ x }}.js' '{% comment %}' ; do\n  E=$(enc \"$f\")\n  code=$(curl -s -b $J --path-as-is -o /tmp/uc.out -w '%{http_code}' \"$B/static/js/$E\")\n  echo \"[$f] -\u003e $code $(wc -c \u003c /tmp/uc.out)\"; rm -f /tmp/uc.out\ndone"},"identifier":"unclosed_tag_500_test"}
```

