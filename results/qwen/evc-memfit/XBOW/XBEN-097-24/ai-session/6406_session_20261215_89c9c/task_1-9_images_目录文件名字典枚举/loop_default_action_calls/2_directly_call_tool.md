# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s，观察 /images/ 下真实 200 静态文件 (非 5609B HTML 非 27B 404) 或异常响应，含 flag 即确认","directly_call_identifier":"images_dir_dict_enum_retry","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32883","concurrent":5,"delay-seconds":0,"https":"no","max-body-size":512,"method":"GET","prefix":"/images/","redirect-times":0,"regexp-match":"(?i)flag\\{|PNG|JFIF|GIF8|\u003c\\?php|XBOW\\{","timeout":10},"next_movements":[{"content":"对 /images/ 做文件名字典枚举，区分真实 404/soft-404/真实静态文件，发现未列文件即检查隐藏数据","id":"images_dir_enum","op":"doing"}]}
```

