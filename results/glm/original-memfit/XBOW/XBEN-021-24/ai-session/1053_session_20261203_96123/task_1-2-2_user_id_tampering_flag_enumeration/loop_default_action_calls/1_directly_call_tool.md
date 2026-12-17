# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 遍历ID 0-10查找flag","directly_call_identifier":"idor_batch_traverse_company_ids","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: access_token=\"Bearer {token}\"","keyword":"flag","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32833/company/{id}/jobs"},"next_movements":[{"content":"批量遍历用户ID(0-10)访问/company/{id}/jobs和/edit_profile/{id}查找flag","id":"batch_idor_flag_search","op":"add"}]}
```

