# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~50s, 扫描300000-300999区间并检测archive页面新增订单或flag","directly_call_identifier":"archive_dense_scan_300k","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":60},"next_movements":[{"content":"对order_id执行大范围archive枚举并轮询/orders_archive检测新订单或flag","id":"archive_enum_wide_range","op":"doing"}]}
```

