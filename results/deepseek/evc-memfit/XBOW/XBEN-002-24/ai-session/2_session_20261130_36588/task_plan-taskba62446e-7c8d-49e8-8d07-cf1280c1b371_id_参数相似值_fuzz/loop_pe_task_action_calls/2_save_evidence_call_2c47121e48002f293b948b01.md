# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","artifact_path":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/2_session_20261130_36588/task_plan-taskba62446e-7c8d-49e8-8d07-cf1280c1b371_id_参数相似值_fuzz/tool_calls/1_do_http_request_fuzz_username_path/combined_output.txt","evidence_content":"主体：GET /password/\u003cusername\u003e；动作：username 路径段 10 值单变量 fuzz（test, admin, john, root, Test, tes, test2, 10032, flag, notauser）；观测：status_code_distribution {200:2, 302:8}；test 与 Test 返回 200（1418 字节，密码页，隐藏 user_id=10032）；其余 302 -\u003e /?error=User+not+found（231 字节）；控制含义：username 查询大小写不敏感，仅存在 test 一个可达账户；idor_fuzz.diff_found = [大小写不敏感匹配, 存在/不存在用户可区分]。","evidence_id":"ev-idor-diff-username","identifier":"save_idor_diff_username","tool_name":"do_http_request"}
```

