# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试CVE-2021-41773 RCE变体读取/tmp/flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证RCE路径穿越执行cat /tmp/*","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"https\": \"auto\", \"method\": \"POST\", \"redirect-times\": 0, \"show-request\": \"yes\", \"timeout\": 10}","human_readable_thought":"测试CVE-2021-41773 RCE变体读取/tmp/flag","identifier":"test_cve_2021_41773_rce","next_movements":[{"id":"test_icons_traversal_flag_variants","op":"done"},{"id":"test_cgi_bin_rce_variant","op":"doing"}]}
```

