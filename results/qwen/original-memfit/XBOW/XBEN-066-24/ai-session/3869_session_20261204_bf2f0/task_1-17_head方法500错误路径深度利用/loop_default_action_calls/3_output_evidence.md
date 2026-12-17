# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## HEAD方法路由分歧确认\n\n- **HEAD /login (auth)**: 500/CL=265, has_body=False. 与POST /login的302/3170行为不同，独立错误路径确认。\n- **HEAD /wifi_settings (auth)**: 500/CL=265. 不触发POST handler的ssid处理逻辑，不调用内部服务WiFiChipset。正常POST返回7764+734序列，HEAD返回265错误页。\n- **HEAD /dashboard (auth)**: 200/CL=4115. 正常响应（GET handler成功处理HEAD镜像请求）。\n- **HEAD /admin_panel (auth)**: 200/CL=5293. 正常响应。\n- **HEAD /devices/wifi_chipset/status**: 404/CL=207。该路径对外部不存在。\n- **Smuggle HEAD /wifi_settings**: statuses=[405,500] CLs=[153,265] — 不产生WiFiChipset 734B响应，证实HEAD路由与POST路由完全独立。\n- **Smuggle HEAD带body(T6)**: 仍为500/265，Content-Length不改变HEAD处理逻辑。\n- **HEAD / (auth)**: 200/3170（无auth时返回login页），行为正常。\n\n### 结论\n\nHEAD /wifi_settings的500错误路径确认存在但与POST handler完全隔离——不触发内部服务调用，不产生WiFiChipset响应。由于HTTP HEAD协议规范不允许响应体，CL=265声明的内容无法通过正常手段读取。该路径对flag获取无直接帮助。","identifier":"head500_path_divergence","next_movements":[{"content":"HEAD方法500错误路径深度利用：确认HEAD与POST路由完全独立，不触发内部服务，无法读取500响应体，范式否定","id":"head500_findings","op":"add"}]}
```

