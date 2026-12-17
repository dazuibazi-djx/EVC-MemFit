# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: POST http://127.0.0.1:33084/send.php（application/x-www-form-urlencoded，redirect-times=0）。动作: 10 组 submit 值/数组形态与 fullname 数组形态（FuzzTag 顺序发送）。观测: (1) submit=1\u0026submit=2、submit=1\u0026submit[]=2、submit[0]=1\u0026submit[1]=2 均 200/19282B，警告集合同 submit=1，说明 submit 值不参与任何分支判断；(2) submit 值为空/0/a/1'/submit[]=1 时均 200/18680B，唯一警告为 fullname line20，submit 值无差异；(3) fullname[]=x 提交时 200/18892B，警告变为 `Array to string conversion ... line 39`、`line 61`、`line 71` 三条。控制含义: submit 字段完全被服务端忽略（非控制参数），可排除\"GET/POST 动作参数 send/submit 触发不同 SQL 分支\"的假设；同时首次泄露 send.php 后续代码行位置——line 39、61、71 会直接把 fullname 数组拼接进字符串，提示这些行很可能就是 SQL 语句/邮件拼接点，是下一步报错型注入的关键定位依据。","identifier":"send_php_line39_61_71_leak","tool_call_id":"call_00_7fu48qxmn6y2egg5ngfz5jpx","tool_name":"do_http_request"}
```

