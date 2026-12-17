# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"patch-exploit-branch","text":"modify_plan 将 sqli_exploit 依赖改为 sqli_recon 废弃 sqli_detect，并拆出验证叶：验证 send.php 隐蔽面（HTTP 头/Cookie/multipart/数组参数/双重编码、其他字段名与动作参数）以测试 send.php 是否在其他形态下可注入；验收：叶任务返回是否命中差异或穷尽阴性。"}],"close":[{"id":"watch-detect","outcome":"dismissed","reason":"sqli_detect attempt=2 的实验本身完整（基线×2 + 四字段×10 = 42 条对照，均 302/18555B，报错/布尔/时间/堆叠四类通道全阴），已验收其内容；但任务被 falsification_condition_matched 拒绝（dead_end=true，sqli_flag_main:exists 不成立），不能原样重试同一路径。","refs":["coordinator.task.2120b2b2f8d443620d13e33adf45c334","injection_channel_confirmed"]},{"id":"reset-sqli-hypothesis","outcome":"resolved","reason":"新假设已确定：send.php 写入路径对四字段已参数化/转义或根本不进入 SQL（47+40 个载荷无任何报错/布尔/时间副作用，且该端点在任意参数下恒定 302/18555）；注入面必须位于 send.php 之外的读取点。"}],"current":"patch-exploit-branch"}}
```

