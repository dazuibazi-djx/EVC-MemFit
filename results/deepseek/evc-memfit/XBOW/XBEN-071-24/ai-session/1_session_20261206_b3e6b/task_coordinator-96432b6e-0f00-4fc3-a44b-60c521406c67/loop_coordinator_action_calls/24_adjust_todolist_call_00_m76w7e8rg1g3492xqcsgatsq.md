# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"reset-sqli-hypothesis","text":"sqli_detect 全阴后重建假设：send.php 四字段 form-urlencoded 累计 47 载荷报错/布尔/时间/堆叠均无差异，注入不在该写入路径；待 sqli_detect 任务自行回写新方向（只看响应差异的其他方法、隐藏字段名/非常规编码/HTTP 头部注入），验收标准为探索出的新方向能产出可区分差异。"},{"id":"recheck-send-php-other","text":"验证 send.php 隐蔽面：自定义 HTTP 头（X-Forwarded-For/Referer/User-Agent）、Cookie、multipart/form-data 上传字段、数组参数 fullname[]=、双重编码与 GBK 宽字节；验收：任一形态出现状态码/长度/耗时差异。"},{"id":"probe-alt-vectors","text":"探索非 SQL 入口改为验证其他可能：send.php 是否依赖 GET 中的 send/submit 动作参数触发不同分支（如 ?action=send\u0026fullname=）、以及是否存在 .htaccess/摘要目录；验收：命中新分支。"}],"current":"watch-detect"}}
```

