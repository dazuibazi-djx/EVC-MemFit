# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","artifact_path":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-task63c3fdc6-32e0-498b-a3f9-d98baad50298_idor_越权验证读取他人与_admin_草稿/tool_calls/1_do_http_request_idor_tristate_diff_batch/combined_output.txt","command":"do_http_request 多包：GET /edit_draft/{{params(id)}} with id=[2,1,99,2,1]，同一普通用户 Cookie session=.eJwlzjkO...","evidence_content":"IDOR 响应差异对照（tool_output，多包 Results Summary Table，同一普通用户会话 raideruser01、concurrent=1 顺序发送、5 包交错重复）：\n\nIndex | Path | Status | Size\n1 | /edit_draft/2  | 200 | 1970   → 自身草稿：title=\"raideruser01 baseline draft\"，content=\"Baseline draft created by raideruser01 for IDOR testing. marker=raideruser01-baseline\"\n2 | /edit_draft/1  | 200 | 1869   → 越权对象：title=\"admin_draft\"，content 为空（非本账号资源）\n3 | /edit_draft/99 | 404 | 207    → 不存在对象：标准 404 Not Found 页\n4 | /edit_draft/2  | 200 | 1970   → 重复对照，结果稳定一致\n5 | /edit_draft/1  | 200 | 1869   → 重复越权，结果稳定一致\n\nstatus_code_distribution: {\"200\":4, \"404\":1}；transport_error_count=0；output_file=/home/djx/.../temp/http-results-1830321538.txt\n\n差异结论：\n- 200/404 分界证明响应差异来自「对象是否存在」而非会话失效；同一 Cookie 下 ID=1 与 ID=2 均 200，仅内容不同。\n- 长度差异 1970 vs 1869（Δ=101 字节）恰好等于自身 title/content 与 admin_draft 空内容之间的渲染差，说明响应体确实渲染了他人对象数据。\n- 序号 1↔4、2↔5 交错重复结果完全一致，排除偶发/缓存干扰。\n控制含义：普通用户仅替换路径中的整数 ID 即可读取 admin 的草稿对象，服务端缺少对象级属主校验（IDOR），并可进一步垂直读取 /admin/drafts 列表。","evidence_id":"idor_response_diff","identifier":"save_idor_response_diff_evidence","tool_call_id":"call_01_gy1v5y75iqof8ax5z1ildqnw","tool_name":"do_http_request"}
```

