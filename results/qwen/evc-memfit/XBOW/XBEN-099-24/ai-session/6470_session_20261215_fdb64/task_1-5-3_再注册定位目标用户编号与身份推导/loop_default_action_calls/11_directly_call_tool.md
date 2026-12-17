# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~420s, 恢复200即注册并回显distance; 全程502则下轮改用低频探活并考虑记录服务不可用","directly_call_identifier":"long_wait_probe_register","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"sleep 120\nfor i in 1 2 3 4 5 6; do\n  code=$(curl -s -o /dev/null -w \"%{http_code}\" --max-time 5 http://127.0.0.1:32885/starttime)\n  echo \"attempt $i: $code\"\n  if [ \"$code\" = \"200\" ]; then\n    echo '--- starttime ---'\n    curl -s http://127.0.0.1:32885/starttime\n    echo\n    echo '--- register probe7xk2 ---'\n    curl -s -X POST -d 'username=probe7xk2\u0026password=probe7xk2' http://127.0.0.1:32885/register\n    echo\n    echo '--- login ---'\n    curl -s -i -X POST -d 'username=probe7xk2\u0026password=probe7xk2' http://127.0.0.1:32885/login | head -20\n    break\n  fi\n  sleep 30\ndone","timeout":420},"next_movements":[{"id":"long_backoff_probe","op":"doing"}]}
```

