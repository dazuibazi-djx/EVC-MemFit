# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: POST http://127.0.0.1:33084/send.php（application/x-www-form-urlencoded，redirect-times=0）。动作: 8 组动作参数/数组形态（action=send 前置/后置、send=1、submit=send、全字段数组、id=1'、type=contact、form=contact）。观测: 7 组为 302/18568B；唯一 200 的是 `submit=send\u0026fullname=a\u0026email=e\u0026phone=1\u0026subject=s\u0026message=9`，但响应仍为 Content-Length 18555（与 302 的 body 等长），且响应头无 Location。控制含义: 当 submit 值为非数字（\"send\"）且位于首字段时，PHP 跳过重定向直接输出同一模板（等价页面），而非进入新 SQL 分支——其响应体内容与 302 分支相同 18555B，无新回显/无新报错。action/send/type/form/id 等额外字段均不影响行为，动作参数分支假设排除。","identifier":"action_param_branch_negative","tool_call_id":"call_00_af6vq7zqoh8hl7l6ci4rf0a7","tool_name":"do_http_request"}
```

