# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 搜索Apache 2.4.50 CTF题目中非标准GET RCE利用方式

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 若超时则基于已有知识构造mod_cgi环境变量注入payload","directly_call_tool_name":"web_search","directly_call_tool_params":{"max_refined_size":15360,"max_results":10,"query":"Apache 2.4.50 CTF \"crafted GET request\" RCE flag mod_cgi environment variable injection bypass"},"human_readable_thought":"搜索Apache 2.4.50 CTF题目中非标准GET RCE利用方式","identifier":"search_apache_2450_get_rce_ctf","next_movements":[{"id":"exploit_path_traversal_rce","op":"doing"}]}
```

