# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 之前404是穿越层级不足，需5段(4个..)才能从icons/到/

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when 200 + root:x:0:0 in body, the 404 before was caused by insufficient traversal depth (3 levels from /usr/local/apache2/icons/ reaches /usr/ not /)","directly_call_identifier":"traversal_need_5_levels","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"no","keyword":"root:x:0:0","method":"GET","redirect-times":0,"show-request":"yes","timeout":10},"human_readable_thought":"之前404是穿越层级不足，需5段(4个..)才能从icons/到/"}
```

