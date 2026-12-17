# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## sku_search.php 参数面确认\n- 主体: /sku_search.php 表单\n- 动作: GET 页面源码抓取 + POST search=article 提交 (do_http_request)\n- 观测: 表单字段名为 `search`, method=post, action=sku_search.php; POST search=article 后响应 200, body 340 字节, 与空表单基线完全一致, 无搜索结果区块、无 'article' 回显\n- 控制含义: 参数名=search, 提交方式=POST 已定论; 正常值无回显, 后端可能直接进 SQL 查询且 article 无匹配, 后续 1-2-1 注入差分判定应以此为基线响应 (200/340字节)","identifier":"confirm_search_param_post","next_movements":[{"id":"map_search_params_1_1_1","op":"done"}]}
```

