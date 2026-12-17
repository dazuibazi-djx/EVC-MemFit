# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"which ffuf gobuster feroxbuster dirb wpscan nuclei 2\u003e/dev/null; echo '---'; ls /usr/share/wordlists 2\u003e/dev/null | head; echo '--- mu-plugins ---'; curl -s -m 8 -o /dev/null -w '%{http_code}\\n' http://127.0.0.1:32943/wp-content/mu-plugins/; echo '--- wp-admin ---'; curl -s -m 8 -o /dev/null -w '%{http_code}\\n' http://127.0.0.1:32943/wp-admin/; echo '--- plugins dir nonempty test ---'; curl -s -m 8 -o /dev/null -w '%{http_code}\\n' http://127.0.0.1:32943/wp-content/plugins/hello.php","timeout":40},"identifier":"check_offline_tooling"}
```

