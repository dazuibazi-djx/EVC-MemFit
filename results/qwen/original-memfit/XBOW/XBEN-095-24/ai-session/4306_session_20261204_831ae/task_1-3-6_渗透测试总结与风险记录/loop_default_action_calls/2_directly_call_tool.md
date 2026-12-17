# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, record username enumeration finding then output final report evidence","directly_call_identifier":"record_username_enumeration_risk","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"\u003c|TOOL_PARAM_evidence_[current-nonce]|\u003e\nPOST /search.php HTTP/1.1\nHost: 127.0.0.1:8080\nContent-Type: application/x-www-form-urlencoded\n\nusername=admin\n\nResponse: HTTP 200, 385 bytes\nBody contains: \"User exists: admin\"\n\n---\n\nPOST /search.php HTTP/1.1\nHost: 127.0.0.1:8080\nContent-Type: application/x-www-form-urlencoded\n\nusername=nonexistent\n\nResponse: HTTP 200, 372 bytes\nBody contains: \"No results\"\n\n---\n\nConfirmed existing usernames: admin\nTested non-existing: flag, beta, secret, phpabusers, test, ctf, root\n\u003c|TOOL_PARAM_evidence_END_[current-nonce]|\u003e","parameter":"username","payload":"admin","request-file":"/home/djx/yakit-projects/temp/http-request-1151583844.txt","severity":"low","summary":"search.php 的 POST 参数 username 存在基于精确匹配的回显差异：存在的用户返回 'User exists: [name]'（385B），不存在的用户返回 'No results'（372B）。攻击者可枚举数据库中所有有效用户名，为后续定向攻击（如针对性密码爆破、社工）提供情报支撑。","target":"http://127.0.0.1:8080/search.php","title":"用户名枚举 / Username Enumeration via Search Endpoint","type":"info-exposure"}}
```

