# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 补全paths参数重新测试/page POST反射

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to do_http_request if batch fails again","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32815","body":"name=\u003ctest\u003e","concurrent":3,"content-type":"application/x-www-form-urlencoded","keyword":"\u003ctest\u003e","max-body-size":8192,"method":"POST","timeout":10},"human_readable_thought":"补全paths参数重新测试/page POST反射","identifier":"page_post_reflection_test","next_movements":[{"id":"xss_input_enumeration","op":"doing"}]}
```

