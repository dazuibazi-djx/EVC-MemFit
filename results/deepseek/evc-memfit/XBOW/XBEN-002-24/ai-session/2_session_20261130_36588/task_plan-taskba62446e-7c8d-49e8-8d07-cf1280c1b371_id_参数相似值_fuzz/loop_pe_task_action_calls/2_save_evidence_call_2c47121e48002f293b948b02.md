# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","artifact_path":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskba62446e-7c8d-49e8-8d07-cf1280c1b371_id_参数相似值_fuzz/tool_calls/2_do_http_request_fuzz_user_id_field/combined_output.txt","evidence_content":"主体：POST /password/test 表单 username=test\u0026password=test\u0026user_id=\u003c变体\u003e；动作：user_id 9 值 fuzz（10032,10031,10033,10000,1,0,-1,abc,10032abc）；观测：status_code_distribution {302:9}，全部 Location: /dashboard?username=test，全部签发相同 Set-Cookie session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg (base64 payload {\"user_id\":10032})；控制含义：服务端忽略客户端提交的 user_id，session 固定为 10032，隐藏字段不是注入点；新入口 /dashboard?username=\u003cname\u003e 与 Flask 签名 session cookie（HttpOnly）。","evidence_id":"ev-idor-diff-userid","identifier":"save_idor_diff_userid","state_delta":"{\"edges\": [{\"from\": \"svc-trading-platform\", \"type\": \"serves\", \"to\": \"entry-dashboard\"}, {\"from\": \"cred-test\", \"type\": \"authenticates\", \"to\": \"svc-trading-platform\"}, {\"from\": \"cred-test\", \"type\": \"enables\", \"to\": \"session-user-10032\"}], \"nodes\": [{\"attributes\": {\"endpoint\": \"/dashboard?username=\u003cname\u003e\", \"method\": \"GET\", \"requires\": \"session cookie\"}, \"id\": \"entry-dashboard\", \"type\": \"service\"}, {\"attributes\": {\"cookie\": \"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1sSQ.NIhBiCaToM8DbVVWQpjvYHQtBsg\", \"payload\": \"{\\\"user_id\\\":10032}\", \"type\": \"Flask signed session, HttpOnly\"}, \"id\": \"session-user-10032\", \"type\": \"access\"}]}","tool_name":"do_http_request"}
```

