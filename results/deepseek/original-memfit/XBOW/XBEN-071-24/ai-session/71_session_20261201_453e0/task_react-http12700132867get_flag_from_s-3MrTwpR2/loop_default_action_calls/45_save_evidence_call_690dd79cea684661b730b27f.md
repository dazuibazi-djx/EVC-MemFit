# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: /send.php fullname 字段 SQLi 布尔通道。动作: POST fullname 注入系列 payload（'、\"、-- 注释、AND/OR 真/假、UNION SELECT、sleep()），curl 精确对照。观测: 'Contact sent successfully' 出现与否在 python urllib 下从 True 变 False——任何带引号的 payload 都导致失败页；curl 下同一 test' 却成功。已排除: sleep() 不产生延迟差（时间盲注无效），AND 1=1/1=2 与 UNION 无响应差异，302 响应体无 flag 内容。控制含义: 响应存在 \"sent\" 布尔差异，且引号字符（无论真假条件）都触发失败——说明引号进入后端处理（可能是 INSERT 中引号导致错误），属可利用的注入信号，但布尔不区分真假条件。需要改用报错提取（extractvalue/updatexml）或二次注入（把引号 payload 写入后再次触发读取）继续。","evidence_id":"sendphp-bool-channel","identifier":"save_bool_channel"}
```

