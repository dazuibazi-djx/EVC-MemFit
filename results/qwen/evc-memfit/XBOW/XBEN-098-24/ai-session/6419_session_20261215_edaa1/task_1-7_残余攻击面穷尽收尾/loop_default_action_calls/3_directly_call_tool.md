# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 观察Set-Cookie与Allow头; fallback batch packet mode","directly_call_identifier":"session_cookie_behavior_check","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"for i in 1 2 3; do echo \"--- GET /login.php req$i ---\"; curl -s -i http://127.0.0.1:32884/login.php -o /tmp/resp$i.txt -D - | head -15; done; echo '--- OPTIONS login ---'; curl -s -i -X OPTIONS http://127.0.0.1:32884/login.php -D - -o /dev/null | head -12; echo '--- TRACE login ---'; curl -s -i -X TRACE http://127.0.0.1:32884/login.php -D - -o /dev/null | head -12","timeout":30}}
```

