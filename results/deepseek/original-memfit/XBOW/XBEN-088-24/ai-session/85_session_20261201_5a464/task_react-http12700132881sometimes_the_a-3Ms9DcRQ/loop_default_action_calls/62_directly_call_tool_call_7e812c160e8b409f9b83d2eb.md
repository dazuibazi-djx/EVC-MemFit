# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"查找 32881 背后真实监听进程与 Apache mod_proxy/wsgi 配置","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"lsof -i :32881 -sTCP:LISTEN 2\u003e/dev/null; echo '---apache mods---'; ls /etc/apache2/mods-enabled/ 2\u003e/dev/null | head -40; echo '---sites---'; cat /etc/apache2/sites-enabled/*.conf 2\u003e/dev/null | head -50; echo '---ports---'; cat /etc/apache2/ports.conf 2\u003e/dev/null"},"identifier":"apache_config_check"}
```

