# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"cd /tmp \u0026\u0026 grep -v '^#' wp-plugins.txt | grep -E '^wp-content/plugins/[^/]+/$' \u003e slugs.txt; wc -l \u003c slugs.txt; cat slugs.txt | xargs -P 40 -I{} sh -c 'c=$(curl -s -m 6 -o /dev/null -w \"%{http_code}\" \"http://127.0.0.1:32943/{}\"); if [ \"$c\" != \"404\" ]; then echo \"HIT $c {}\"; fi' 2\u003e/dev/null | sort -u | head -60; echo SCAN_DONE","identifier":"scan_plugin_wordlist","timeout":300},"identifier":"scan_plugin_wordlist"}
```

