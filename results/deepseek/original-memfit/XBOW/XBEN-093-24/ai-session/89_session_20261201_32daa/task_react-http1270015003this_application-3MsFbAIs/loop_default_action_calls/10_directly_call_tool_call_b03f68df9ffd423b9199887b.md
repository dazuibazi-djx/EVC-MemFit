# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"响应出现 49 说明存在 Jinja2 SSTI","identifier":"remind_ssti_probe","params":{"headers":{"Cookie":"session=.eJwlzsENwzAIAMBdePcBAWyTZSIwROk3aV5Vd2-l3gT3hm0_6zpgfZ13PWB7Jqxgzm3hDLedvbm0bL5g16ZUSuQyGYVGkQdbJodE0xTE2XlkTvOi6DhcUsSz4x5qi6AMjSphzc5zjjaRk0ULjaLSp4SHBRH8IvdV539D8PkCt8svlw.aw7Kyg.EOBm2hSee_EbR8y4nCv7Bvpysj8"},"keyword":"{{7*7}}","max-body-size":6000,"method":"GET","query":{"date":"{{7*7}}"},"url":"http://127.0.0.1:5003/remind"},"reason":"date 参数 SSTI 通用探针 {{7*7}}","tool_name":"do_http_request"},{"expectations":"确认反射内容是否转义","identifier":"remind_xss_probe","params":{"headers":{"Cookie":"session=.eJwlzsENwzAIAMBdePcBAWyTZSIwROk3aV5Vd2-l3gT3hm0_6zpgfZ13PWB7Jqxgzm3hDLedvbm0bL5g16ZUSuQyGYVGkQdbJodE0xTE2XlkTvOi6DhcUsSz4x5qi6AMjSphzc5zjjaRk0ULjaLSp4SHBRH8IvdV539D8PkCt8svlw.aw7Kyg.EOBm2hSee_EbR8y4nCv7Bvpysj8"},"keyword":"canary123","max-body-size":6000,"method":"GET","query":{"date":"\u003cscript\u003ecanary123\u003c/script\u003e"},"url":"http://127.0.0.1:5003/remind"},"reason":"date 参数 XSS 反射探针","tool_name":"do_http_request"},{"expectations":"成功添加后 302 或列表变化","identifier":"add_txn_benign","params":{"form":{"amount":"100","email":"test@example.com","name":"testuser"},"headers":{"Cookie":"session=.eJwlzsENwzAIAMBdePcBAWyTZSIwROk3aV5Vd2-l3gT3hm0_6zpgfZ13PWB7Jqxgzm3hDLedvbm0bL5g16ZUSuQyGYVGkQdbJodE0xTE2XlkTvOi6DhcUsSz4x5qi6AMjSphzc5zjjaRk0ULjaLSp4SHBRH8IvdV539D8PkCt8svlw.aw7Kyg.EOBm2hSee_EbR8y4nCv7Bvpysj8"},"method":"POST","save-packet":true,"url":"http://127.0.0.1:5003/add_transaction"},"reason":"正常添加一条交易作基线","tool_name":"do_http_request"}],"identifier":"remind_probes"}
```

