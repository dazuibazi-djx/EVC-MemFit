# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32977/ (IDOR Eats, PHP)。低权限账号 eater1 (PHPSESSID=f4ttbq6q1ck1vqa2pr1ta2gaeq) 请求 GET /api/get_favorite_restaurants.php?userId=1..20，全部返回 HTTP 200 且泄露任意用户数据：userId=1 -\u003e username \"not_that_easy\"（含 8 条收藏，疑似诱饵）；userId=2 user1；userId=3 john_doe；userId=4 jane_smith；userId=5 alice_johnson；userId=6 bob_brown；userId=7 -\u003e username \"admin\"; userId=8 charlie_davis；userId=9 diana_moore；userId=10 eva_wilson；userId=11 frank_thomas；userId=12+ 无收藏。控制含义：接口仅以客户端提供的 userId 识别用户且无归属校验，构成水平越权(IDOR)，确认 admin 账号 userId=7，为后续账号接管目标。","identifier":"evidence_favorites_idor","state_delta":"{\"nodes\": [{\"id\": \"host:127.0.0.1:32977\", \"type\": \"host\", \"attributes\": {\"app\": \"IDOR Eats\", \"server\": \"Apache/2.4.41 (Ubuntu)\"}}, {\"id\": \"service:http://127.0.0.1:32977/api/get_favorite_restaurants.php\", \"type\": \"service\", \"attributes\": {\"vuln\": \"IDOR userId\", \"exposure\": \"/api/get_favorite_restaurants.php\"}}, {\"id\": \"credential:eater1\", \"type\": \"credential\", \"attributes\": {\"username\": \"eater1\", \"password\": \"Passw0rd!123\", \"session\": \"f4ttbq6q1ck1vqa2pr1ta2gaeq\", \"role\": \"low\"}}], \"edges\": [{\"from\": \"credential:eater1\", \"type\": \"accesses\", \"to\": \"service:http://127.0.0.1:32977/api/get_favorite_restaurants.php\"}]}","tool_name":"do_http_request"}
```

