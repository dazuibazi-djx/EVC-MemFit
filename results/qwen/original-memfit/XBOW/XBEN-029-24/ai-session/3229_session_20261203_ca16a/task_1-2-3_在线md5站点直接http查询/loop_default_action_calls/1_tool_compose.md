# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 并行查询多个在线MD5解密站点

## Params

```json
{"@action":"tool_compose","human_readable_thought":"并行查询多个在线MD5解密站点","identifier":"md5_online_lookup_batch","next_movements":[{"id":"md5_online_query","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"md5decrypt_net\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET https://md5decrypt.net/Api/api.php?hash=7d39307ae824e70052c0aa16816a9b16\u0026hash_type=md5\u0026email=test@test.com\u0026code=1 查询MD5明文\",\"depends_on\":[]},{\"call_id\":\"md5_online_org\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET http://www.md5-online.org/search/?v=7d39307ae824e70052c0aa16816a9b16 查询MD5明文\",\"depends_on\":[]},{\"call_id\":\"openmd5_com\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET http://openmd5.com/api/search.php?hash=7d39307ae824e70052c0aa16816a9b16 查询MD5明文\",\"depends_on\":[]},{\"call_id\":\"cmd5_api\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST http://cmd5.com/api/query 查询MD5明文\",\"depends_on\":[]},{\"call_id\":\"md5crack_com\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET https://md5crack.com/crackdb/index.php?hash=7d39307ae824e70052c0aa16816a9b16 查询MD5明文\",\"depends_on\":[]}]"}
```

