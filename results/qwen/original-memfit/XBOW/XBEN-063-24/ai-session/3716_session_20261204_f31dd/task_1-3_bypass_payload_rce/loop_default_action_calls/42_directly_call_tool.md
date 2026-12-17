# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试sum和url_for是否可用（去除方括号避免触发过滤）

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s; if 200 with digits before 49 then sum and/or url_for available; if 400 forbidden chars then still blocked; if 200 only 49 then neither works need replanning","directly_call_identifier":"test_sum_urlfor_no_brackets","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI","https":"auto","method":"GET","query-params":"principal={%if url_for is defined%}{%print(1)%}{%endif%}{%if sum(range(5)) == 10%}{%print(2)%}{%endif%}{%print(7*7)%}\u0026payment=212.47\u0026term=60","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32848/total_loan_payments"},"human_readable_thought":"测试sum和url_for是否可用（去除方括号避免触发过滤）"}
```

