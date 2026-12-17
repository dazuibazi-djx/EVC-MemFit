# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探测/page/路径GET参数反射与响应差异

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to do_http_request if batch fails","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32815","concurrent":5,"delay-seconds":0,"https":"auto","keyword":"\u003ctest\u003e","max-body-size":8192,"method":"GET","paths":"/page/","query-params":"name=\u003ctest\u003e\u0026q=\u003ctest\u003e\u0026input=\u003ctest\u003e\u0026id=\u003ctest\u003e\u0026search=\u003ctest\u003e\u0026value=\u003ctest\u003e","redirect-times":3,"timeout":10},"human_readable_thought":"探测/page/路径GET参数反射与响应差异","identifier":"page_trailing_slash_probe","next_movements":[{"id":"xss_input_enumeration","op":"doing"}]}
```

