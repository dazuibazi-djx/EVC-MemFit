# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"保持会话 Cookie 拉取 profile / loan_details / home 页面，寻找模板注入点","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cd /tmp \u0026\u0026 rm -f cj.txt \u0026\u0026 curl -s -i -c cj.txt -b cj.txt -X POST -d 'username=test\u0026password=test' http://127.0.0.1:32931/login | head -30 \u0026\u0026 echo '=== COOKIE JAR ===' \u0026\u0026 cat cj.txt \u0026\u0026 echo '=== /profile ===' \u0026\u0026 curl -s -b cj.txt http://127.0.0.1:32931/profile \u0026\u0026 echo '=== /loan_details ===' \u0026\u0026 curl -s -b cj.txt http://127.0.0.1:32931/loan_details \u0026\u0026 echo '=== /home ===' \u0026\u0026 curl -s -b cj.txt http://127.0.0.1:32931/home","timeout":60},"identifier":"session_pages_fetch"}
```

