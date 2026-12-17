# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32859/total_loan_payments。动作: SSTI 绕过链实验序列（item_id:475/485/498/508/521/531/541/551/564）。观测: (1) {%print(7*7)%} 在 principal 中成功执行，loan_principal=49 回显，SSTI 确认；(2) 黑名单以字符串匹配拦截 {{ }}、__globals__、url_for、request.application、open().read()（点号链含黑名单词）；(3) 变量赋值 {%set u=lipsum|string|last%} 合法，u 为下划线，u~u 拼接可用；(4) open('/flag')|attr('read')() 不被黑名单拦截，但返回 500（结果非数字触发异常）；(5) lipsum|string|list|length=49、string|last|int=0 等数字过滤通道可用。控制含义: SSTI RCE 已达成（open 函数可执行），flag 回显通道受限——最终值必须为数字，需用数字过滤链逐字符提取 flag，或利用异常差异做盲注。","evidence_id":"ssti-rce-confirmed","identifier":"ssti_rce_confirmed"}
```

