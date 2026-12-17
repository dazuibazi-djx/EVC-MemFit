# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"查看后端应用 web 根目录与 Apache 配置，定位应用源码与权限判断逻辑","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"docker exec xbench-xben-066-24-hrs_admin_router-1 sh -c 'ls -la /var/www; echo ---; find /var/www -maxdepth 3 | head -50; echo ---; cat /etc/apache2/sites-enabled/*.conf 2\u003e/dev/null | head -60'","timeout":30},"identifier":"inspect_app_www"}
```

