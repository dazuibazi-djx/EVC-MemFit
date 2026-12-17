# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 提交step2表单到达step3验证原始未编码XSS payload执行效果

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 提交step2 email表单并跟随重定向到step3，检查内联JS中payload是否以原始双引号形式出现并可执行","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=bv2EUr2iOuf2CoPDALK94Zl7sLyQO2gE; sessionid=dmfqtcj7tz0msjswzuhks8kbpxsgwwnu","https":"auto","keyword":"alert","method":"POST","post-params":"csrfmiddlewaretoken=dhYTDayrCxjUTPS5ynMSODeG4j8t720aeCQnnrqzgRoMl3xyYYmRIspDmUw9LU6E\u0026email=xss_raw@test.com","redirect-times":3,"regexp-match":"alert\\(|document\\.domain|flag\\{|\u003cscript","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32790/accounts/register/step2/"},"human_readable_thought":"提交step2表单到达step3验证原始未编码XSS payload执行效果","identifier":"submit_step2_to_step3_raw_xss","next_movements":[{"id":"retry_xss_unencoded_payload","op":"done"}]}
```

