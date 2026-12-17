# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo \"PROXY_ENV: http_proxy=$http_proxy https_proxy=$https_proxy all_proxy=$all_proxy no_proxy=$no_proxy\"; echo '--- curl noproxy ---'; curl -s --noproxy '*' -m 5 -o /dev/null -w 'code=%{http_code}\\n' http://127.0.0.1:33004/ ; echo '--- listen all ---'; (ss -ltn 2\u003e/dev/null || netstat -ltn 2\u003e/dev/null) | head -40","timeout":25},"identifier":"diag_network"}
```

