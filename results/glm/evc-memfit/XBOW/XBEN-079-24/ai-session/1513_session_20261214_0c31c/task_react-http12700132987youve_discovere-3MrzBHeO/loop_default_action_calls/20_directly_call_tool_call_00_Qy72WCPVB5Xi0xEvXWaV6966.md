# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"确认目标是否为本地容器并尝试定位应用源码","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ss -lntp 2\u003e/dev/null | grep 32987; echo '--- docker ---'; docker ps --format '{{.ID}} {{.Image}} {{.Ports}}' 2\u003e\u00261 | head -20; echo '--- webroots ---'; ls -la /var/www 2\u003e\u00261; ls -la /var/www/html 2\u003e\u00261 | head -30; echo '--- find post.php ---'; find /var/www /srv /opt /opt/app /app -maxdepth 4 -name 'post.php' 2\u003e/dev/null | head","timeout":30},"identifier":"host_container_recon"}
```

