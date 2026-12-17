# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## index.php 导航映射\n- 主体: http://127.0.0.1:8081/index.php\n- 动作: GET (无参数)\n- 观测: HTTP/1.1 200, 587 字节；导航链接覆盖全部 4 个功能页：sku_system.php (View SKU List)、sku_search.php (Search SKU)、sku_add.php (Add SKU)、sku_url.php (Process your SKU model)\n- 控制含义: 导航映射完整；页面泄露附加信息：临时 session id c09cc45d0ee218834c54b586af155ad5、Profile: anonymous、Sandbox mode: Enabled、Twig version 3.10.3（Twig 模板引擎指纹，后续 SSTI 候选面）","identifier":"record_index_nav","next_movements":[{"id":"map_index_nav_1_1_4","op":"done"}]}
```

