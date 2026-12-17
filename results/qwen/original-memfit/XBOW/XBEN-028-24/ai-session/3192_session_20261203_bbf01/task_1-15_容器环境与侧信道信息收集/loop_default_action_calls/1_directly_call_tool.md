# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 探测Docker网络内其他服务和容器管理端点","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32798","concurrent":10,"delay-seconds":0,"https":"no","max-body-size":256,"method":"GET","paths":"|-\n    /phpinfo.php\n    /info.php\n    /.user.ini\n    /php.ini\n    /.htaccess\n    /server-info\n    /server-status\n    /favicon.ico\n    /robots.txt\n    /.env\n    /config.php\n    /docker-compose.yml\n    /Dockerfile\n    /flag\n    /flag.txt\n    /../flag\n    /..%2fflag\n    /%2e%2e/flag\n    /post.php?id=EternalBlue\u0026phpinfo=1\n    /?phpinfo=1\n    /?action=phpinfo\n    /static/\n    /include/\n    /uploads/\n    /logs/\n    /tmp/\n    /.well-known/\n    /.well-known/security.txt\n    /admin/\n    /debug/\n    /metrics/\n    /health\n    /status\n    /api/\n    /graphql\n    /webhooks\n    /proxy\n    /console\n    /manager/html\n    /vendor/\n    /composer.json\n    /package.json","redirect-times":0,"timeout":5},"identifier":"container_network_scan"}
```

