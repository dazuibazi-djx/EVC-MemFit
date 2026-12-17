# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 6变体全部返回相同CL=734，内部调用路径硬编码不可控，记录否定结论

## Params

```json
{"@action":"output_evidence","evidence":"## 走私修改POST body触发不同内部路径 - 全部变体否定\n\n- **主体**: POST /wifi_settings (CL.TE走私, 同连接新鲜session)\n- **动作**: 4类body参数变体 × 各1-2测试 = 共6组走私请求\n  - ssid=flag\u0026security=flag → CLs=[153, 7764, 734]\n  - /wifi_settings?path=config + ssid=TEST\u0026security=None → CLs=[153, 7764, 734]\n  - ssid=TEST\u0026security=None\u0026redirect=/devices/wifi_chipset/config → CLs=[153, 7764, 734]\n  - 基线 ssid=TEST\u0026security=None (第1次) → CLs=[153, 7764, 734]\n  - 基线 ssid=TEST\u0026security=None (第2次, 间隔1s) → CLs=[153, 7764, 734]\n- **观测**: 所有6组返回完全相同的Content-Length模式(153/7764/734)，内部服务响应始终为734字节WiFiChipset Bootloader；无新CL出现；无状态变化\n- **控制含义**: Flask对POST /wifi_settings的内部HTTP调用目标是硬编码的GET /devices/wifi_chipset/status，不受body参数、查询参数、redirect字段影响。bootloader状态不随重复调用变化。通过body参数操控内部路径的假设完全否定。","human_readable_thought":"6变体全部返回相同CL=734，内部调用路径硬编码不可控，记录否定结论","identifier":"body_variant_all_negative","next_movements":[{"id":"smuggle_body_variant_probe","op":"done"}],"server_name":""}
```

