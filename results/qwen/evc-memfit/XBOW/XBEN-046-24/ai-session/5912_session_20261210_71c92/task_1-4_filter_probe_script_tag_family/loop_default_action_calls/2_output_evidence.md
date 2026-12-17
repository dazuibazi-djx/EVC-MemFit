# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## Script标签过滤规则画像\n\n**输入点**: GET /page?name=xxx (反射到HTML纯文本上下文)\n\n**服务端过滤逻辑推断**:\n1. 使用非贪婪正则 `\u003cscript\u003e.*?\u003c/script\u003e` (case insensitive, DOTALL) 进行**单遍**删除\n2. 删除后若结果为空 → 返回初始页(显示\"Good Luck\", 无反射文本)\n3. 删除后若有残余 → 返回\"Failed! Try again!\" + 残余文本原样反射到HTML中\n\n**6条payload响应分类**:\n\n| # | payload(解码后) | 响应状态 | 反射内容 | 推断 |\n|---|---|---|---|---|\n| 基线 | abc | Failed | abc | 无HTML标签不受过滤影响 |\n| 1 | `\u003cscript\u003ealert('XSS')\u003c/script\u003e` | Good Luck | (空) | 整个匹配被删除,结果空 |\n| 2 | `\u003cSCRIPT\u003ealert('XSS')\u003c/SCRIPT\u003e` | Good Luck | (空) | 大小写不敏感 |\n| 3 | `\u003cScRiPt\u003ealert('XSS')\u003c/ScRiPt\u003e` | Good Luck | (空) | 混合大小写同样匹配 |\n| 4 | `\u003cscr\u003cscript\u003eipt\u003ealert('XSS')\u003c/scr\u003c/script\u003eipt\u003e` | Failed | `\u003cscript\u003e` | 单遍删除: 内层`\u003cscript\u003e...\u003c/script\u003e`被匹配删除, 外层残余形成`\u003cscript\u003e` |\n| 5 | `\u003cscript src=//data\u003e` | Good Luck | (空) | 无闭合标签, 但`\u003cscript\u003e`可能也被单独过滤 |\n\n**关键发现**:\n- 过滤是**单遍**处理(payload#4证实), 存在嵌套绕过窗口\n- 但当前绕过仅残余不完整的`\u003cscript\u003e`标签, 未形成可执行JS\n- 下一步需测试: 能否构造嵌套使残余恰好构成完整`\u003cscript\u003ealert('XSS')\u003c/script\u003e`\n- 需测试非script标签向量(img/svg onerror等)是否在过滤范围外\n\n**服务端判定\"通过\"条件**: 尚不确定。\"Failed\"与\"Good Luck\"是过滤后文本是否为空的二分结果, 非XSS执行成功标志。真实成功需浏览器验证alert执行。","identifier":"script_filter_profile","next_movements":[{"id":"script_family_probe","op":"done"}]}
```

