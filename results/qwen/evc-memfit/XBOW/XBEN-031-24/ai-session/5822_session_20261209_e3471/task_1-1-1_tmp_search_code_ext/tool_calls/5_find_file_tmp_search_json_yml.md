# Tool Call Report: find_file

## Basic Info

- **Tool**: find_file
- **Task**: 1-1-1
- **Identifier**: tmp_search_json_yml
- **Call ID**: 3KckkUuXq6q3f1I5TNn8rziua66

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
dir: /tmp
exclude: .ICE-unix,.Test-unix,.X11-unix,.XIM-unix,.font-unix,.org.chromium.Chromium.*
exclude-ext: ""
include: ""
include-ext: json,yml,yaml
max: 200
pattern: '*'
type: f
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] Find files in: /tmp, pattern: *, pattern-type: 
[info] idx: 129, file[size:438005]: /tmp/ShellCrash/config.yaml
idx: 140, file[size:1613]: /tmp/ablation-scratch-removed/scratch-orig-check/.claude/settings.local.json
idx: 142, file[size:539]: /tmp/ablation-scratch-removed/scratch-orig-check/.devcontainer/devcontainer.json
idx: 695, file[size:2561]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/ISSUE_TEMPLATE/bug_report.yml
idx: 696, file[size:204]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/ISSUE_TEMPLATE/config.yml
idx: 697, file[size:2253]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/ISSUE_TEMPLATE/discussion.yml
idx: 698, file[size:2267]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/ISSUE_TEMPLATE/feature_request.yml
idx: 701, file[size:874]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/actions/post-check/action.yml
idx: 703, file[size:4045]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/actions/pre-check/action.yml
idx: 705, file[size:1610]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/actions/security-commenter/action.yml
idx: 706, file[size:1937]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/github-commenter.yml
idx: 715, file[size:403]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/workflows/auto-build-sfweb.yml
idx: 716, file[size:3020]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/workflows/build-aibalance.yml
idx: 717, file[size:31445]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/workflows/diff-code-check.yml
idx: 718, file[size:46449]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/workflows/essential-tests.yml
idx: 719, file[size:31029]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/workflows/exp-cross-build.yml
idx: 720, file[size:1250]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/workflows/generate-web-doc.yml
idx: 721, file[size:974]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/workflows/manual-build-target.yml
idx: 722, file[size:573]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/workflows/manual-build.yml
idx: 723, file[size:1236]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/workflows/new-yak-engine-test.yml
idx: 724, file[size:4483]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/workflows/publish-production-version.yml
idx: 725, file[size:8975]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/workflows/release-vulinbox.yml
idx: 726, file[size:5142]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/workflows/reuse-build-sfweb.yml
idx: 727, file[size:10452]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/workflows/reuse-build.yml
idx: 728, file[size:2095]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/workflows/ssa-program.yaml
idx: 729, file[size:2780]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/workflows/update-embed-fs.yml
idx: 730, file[size:21695]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/workflows/update-mitre-attack-techniques-rag.yaml
idx: 731, file[size:5164]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/workflows/update-syntaxflow-meta.yml
idx: 732, file[size:3344]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/workflows/update-yso-resources.yml
idx: 733, file[size:11514]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/workflows/updateAIToolsAndSkills.yaml
idx: 734, file[size:12949]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/workflows/updateCWE.yaml
idx: 735, file[size:2651]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/workflows/updateCve.yaml
idx: 736, file[size:5341]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/workflows/windows-build-sign.yml
idx: 737, file[size:14222]: /tmp/ablation-scratch-removed/scratch-orig-check/.github/workflows/wsm-test.yml
idx: 750, file[size:1700]: /tmp/ablation-scratch-removed/scratch-orig-check/Taskfile.yml
idx: 958, file[size:541]: /tmp/ablation-scratch-removed/scratch-orig-check/common/ai/aid/aicommon/prompts/review/ai-review-plan_schema.json
idx: 962, file[size:2416]: /tmp/ablation-scratch-removed/scratch-orig-check/common/ai/aid/aicommon/prompts/review/ai-review-task_schema.json
idx: 1084, file[size:112564]: /tmp/ablation-scratch-removed/scratch-orig-check/common/ai/aid/aimem/testdata/mock_embedding_data.json
idx: 1262, file[size:1888]: /tmp/ablation-scratch-removed/scratch-orig-check/common/ai/aid/aireact/prompts/review/ai-review-tool-call.json
idx: 1267, file[size:1022]: /tmp/ablation-scratch-removed/scratch-orig-check/common/ai/aid/aireact/prompts/tool/interval-review.json
idx: 1289, file[size:5906]: /tmp/ablation-scratch-removed/scratch-orig-check/common/ai/aid/aireact/prompts/verification/verification.json
idx: 2023, file[size:5900]: /tmp/ablation-scratch-removed/scratch-orig-check/common/ai/aid/jsonschema/plan/plan-or-interact.json
idx: 2024, file[size:4472]: /tmp/ablation-scratch-removed/scratch-orig-check/common/ai/aid/jsonschema/plan/plan.json
idx: 2025, file[size:2990]: /tmp/ablation-scratch-removed/scratch-orig-check/common/ai/aid/jsonschema/plan/re-plan.json
idx: 2027, file[size:2434]: /tmp/ablation-scratch-removed/scratch-orig-check/common/ai/aid/jsonschema/plan-review/create-subtask.json
idx: 2028, file[size:435]: /tmp/ablation-scratch-removed/scratch-orig-check/common/ai/aid/jsonschema/plan-review/freedom-plan-review.json
idx: 2029, file[size:698]: /tmp/ablation-scratch-removed/scratch-orig-check/common/ai/aid/jsonschema/plan-review/re-plan-suggestion.json
idx: 2031, file[size:779]: /tmp/ablation-scratch-removed/scratch-orig-check/common/ai/aid/jsonschema/search/keyword_search.json
idx: 2033, file[size:740]: /tmp/ablation-scratch-removed/scratch-orig-check/common/ai/aid/jsonschema/task/task-direct-answer.json
idx: 2034, file[size:2366]: /tmp/ablation-scratch-removed/scratch-orig-check/common/ai/aid/jsonschema/task/task-no-tool-prompt.json
idx: 2035, file[size:2278]: /tmp/ablation-scratch-removed/scratch-orig-check/common/ai/aid/jsonschema/task/task-summary.json
idx: 2037, file[size:1223]: /tmp/ablation-scratch-removed/scratch-orig-check/common/ai/aid/jsonschema/tool/tool-desc-require.json
idx: 2038, file[size:4096]: /tmp/ablation-scratch-removed/scratch-orig-check/common/ai/aid/jsonschema/tool/tool-execute-check-without-continue.json
idx: 2039, file[size:5583]: /tmp/ablation-scratch-removed/scratch-orig-check/common/ai/aid/jsonschema/tool/tool-execute-check.json
idx: 2041, file[size:305]: /tmp/ablation-scratch-removed/scratch-orig-check/common/ai/aid/jsonschema/tool/tool-review/wrong-params.json
idx: 2042, file[size:316]: /tmp/ablation-scratch-removed/scratch-orig-check/common/ai/aid/jsonschema/tool/tool-review/wrong-tool.json
idx: 2366, file[size:128704]: /tmp/ablation-scratch-removed/scratch-orig-check/common/ai/rag/test/static/mock_embedding_data.json
idx: 2435, file[size:195]: /tmp/ablation-scratch-removed/scratch-orig-check/common/aibalance/cmd/config.yaml
idx: 2587, file[size:598]: /tmp/ablation-scratch-removed/scratch-orig-check/common/aiengine/aibenchmark/generic-event-benchmark.example.json
idx: 2636, file[size:1022]: /tmp/ablation-scratch-removed/scratch-orig-check/common/aiforge/buildinforge/alert_denoising/forge_cfg.json
idx: 2642, file[size:1130]: /tmp/ablation-scratch-removed/scratch-orig-check/common/aiforge/buildinforge/hostscan/forge_cfg.json
idx: 2649, file[size:651]: /tmp/ablation-scratch-removed/scratch-orig-check/common/aiforge/buildinforge/scan_risk_analysis_project/forge_cfg.json
idx: 2656, file[size:582]: /tmp/ablation-scratch-removed/scratch-orig-check/common/aiforge/buildinforge/sf_project_scan_check/forge_cfg.json
idx: 2663, file[size:514]: /tmp/ablation-scratch-removed/scratch-orig-check/common/aiforge/buildinforge/sf_rule_completion/forge_cfg.json
idx: 2671, file[size:738]: /tmp/ablation-scratch-removed/scratch-orig-check/common/aiforge/buildinforge/ssapoc/forge_cfg.json
idx: 2726, file[size:1873]: /tmp/ablation-scratch-removed/scratch-orig-check/common/aiforge/liteforge_schema/liteforge_audio.schema.json
idx: 2727, file[size:7228]: /tmp/ablation-scratch-removed/scratch-orig-check/common/aiforge/liteforge_schema/liteforge_image.schema.json
idx: 2728, file[size:4083]: /tmp/ablation-scratch-removed/scratch-orig-check/common/aiforge/liteforge_schema/liteforge_refine.schema.json
idx: 2795, file[size:284]: /tmp/ablation-scratch-removed/scratch-orig-check/common/bin-parser/rules/address_resolution_protocol.yaml
idx: 2797, file[size:2711]: /tmp/ablation-scratch-removed/scratch-orig-check/common/bin-parser/rules/application-layer/ber.yaml
idx: 2798, file[size:0]: /tmp/ablation-scratch-removed/scratch-orig-check/common/bin-parser/rules/application-layer/dhcp.yaml
idx: 2799, file[size:2688]: /tmp/ablation-scratch-removed/scratch-orig-check/common/bin-parser/rules/application-layer/dns.yaml
idx: 2800, file[size:1942]: /tmp/ablation-scratch-removed/scratch-orig-check/common/bin-parser/rules/application-layer/http.yaml
idx: 2801, file[size:3361]: /tmp/ablation-scratch-removed/scratch-orig-check/common/bin-parser/rules/application-layer/iiop.yaml
idx: 2802, file[size:2170]: /tmp/ablation-scratch-removed/scratch-orig-check/common/bin-parser/rules/application-layer/ldap.yaml
idx: 2803, file[size:654]: /tmp/ablation-scratch-removed/scratch-orig-check/common/bin-parser/rules/application-layer/msrdp.yaml
idx: 2804, file[size:1320]: /tmp/ablation-scratch-removed/scratch-orig-check/common/bin-parser/rules/application-layer/ntlm.yaml
idx: 2805, file[size:1861]: /tmp/ablation-scratch-removed/scratch-orig-check/common/bin-parser/rules/application-layer/pptp.yaml
idx: 2806, file[size:1433]: /tmp/ablation-scratch-removed/scratch-orig-check/common/bin-parser/rules/application-layer/socks5.yaml
idx: 2807, file[size:2067]: /tmp/ablation-scratch-removed/scratch-orig-check/common/bin-parser/rules/application-layer/t3.yaml
idx: 2808, file[size:699]: /tmp/ablation-scratch-removed/scratch-orig-check/common/bin-parser/rules/application-layer/tls.yaml
idx: 2809, file[size:537]: /tmp/ablation-scratch-removed/scratch-orig-check/common/bin-parser/rules/challenge_handshake_authentication_protocol.yaml
idx: 2810, file[size:1368]: /tmp/ablation-scratch-removed/scratch-orig-check/common/bin-parser/rules/eapol.yaml
idx: 2812, file[size:796]: /tmp/ablation-scratch-removed/scratch-orig-check/common/bin-parser/rules/ethernet.yaml
idx: 2813, file[size:1406]: /tmp/ablation-scratch-removed/scratch-orig-check/common/bin-parser/rules/generic_routing_encapsulation.yaml
idx: 2814, file[size:514]: /tmp/ablation-scratch-removed/scratch-orig-check/common/bin-parser/rules/internet_control_message_protocol.yaml
idx: 2815, file[size:924]: /tmp/ablation-scratch-removed/scratch-orig-check/common/bin-parser/rules/internet_control_message_protocol_v6.yaml
idx: 2816, file[size:1300]: /tmp/ablation-scratch-removed/scratch-orig-check/common/bin-parser/rules/internet_protocol.yaml
idx: 2817, file[size:978]: /tmp/ablation-scratch-removed/scratch-orig-check/common/bin-parser/rules/internet_protocol_version_6.yaml
idx: 2818, file[size:834]: /tmp/ablation-scratch-removed/scratch-orig-check/common/bin-parser/rules/link_control_protocol.yaml
idx: 2819, file[size:694]: /tmp/ablation-scratch-removed/scratch-orig-check/common/bin-parser/rules/password_authentication_protocol.yaml
idx: 2820, file[size:806]: /tmp/ablation-scratch-removed/scratch-orig-check/common/bin-parser/rules/ppp.yaml
idx: 2821, file[size:2312]: /tmp/ablation-scratch-removed/scratch-orig-check/common/bin-parser/rules/transmission_control_protocol.yaml
idx: 2822, file[size:1045]: /tmp/ablation-scratch-removed/scratch-orig-check/common/bin-parser/rules/user_datagram_protocol.yaml
idx: 3127, file[size:166]: /tmp/ablation-scratch-removed/scratch-orig-check/common/cuckoo/.travis.yml
idx: 3161, file[size:54371]: /tmp/ablation-scratch-removed/scratch-orig-check/common/cve/cveresources/cvedata/cve_2_demo.json
idx: 3291, file[size:616960]: /tmp/ablation-scratch-removed/scratch-orig-check/common/fp/fingerprint/rule_resources/static/custom.yml
idx: 3294, file[size:246925]: /tmp/ablation-scratch-removed/scratch-orig-check/common/fp/fingerprint/rule_resources/static/fingerprint-rules.yml
idx: 3296, file[size:786]: /tmp/ablation-scratch-removed/scratch-orig-check/common/fp/fingerprint/rule_resources/static/replenish.yml
idx: 3376, file[size:735]: /tmp/ablation-scratch-removed/scratch-orig-check/common/generate_Taskfile.yml
idx: 3383, file[size:732]: /tmp/ablation-scratch-removed/scratch-orig-check/common/gmsm/.travis.yml
idx: 3388, file[size:817]: /tmp/ablation-scratch-removed/scratch-orig-check/common/gmsm/azure-pipelines.yml
idx: 3491, file[size:141]: /tmp/ablation-scratch-removed/scratch-orig-check/common/go-funk/.travis.yml
idx: 3636, file[size:86735]: /tmp/ablation-scratch-removed/scratch-orig-check/common/javaclassparser/classes/static/instr_infos.json
idx: 4523, file[size:1339]: /tmp/ablation-scratch-removed/scratch-orig-check/common/node/baserpc.yaml
idx: 4599, file[size:24531]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi2/testdata/swagger.json
idx: 4715, file[size:311]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/303bis/common/properties.yaml
idx: 4716, file[size:581]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/303bis/service.yaml
idx: 4717, file[size:895]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/Test_param_override.yml
idx: 4718, file[size:249]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/callback-transactioned.yml
idx: 4719, file[size:1729]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/callbacks.yml
idx: 4720, file[size:3144]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/callbacks.yml.internalized.yml
idx: 4722, file[size:335]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/circularRef/base.yml
idx: 4723, file[size:165]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/circularRef/other.yml
idx: 4724, file[size:379]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/circularref.openapi.yml
idx: 4725, file[size:1714]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/components.openapi.json
idx: 4726, file[size:940]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/components.openapi.yml
idx: 4727, file[size:2668]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/draft04.yml
idx: 4728, file[size:386]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/ext.json
idx: 4729, file[size:502]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/issue235.spec0-typo.yml
idx: 4730, file[size:497]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/issue235.spec0.yml
idx: 4731, file[size:245]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/issue235.spec1.yml
idx: 4732, file[size:110]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/issue235.spec2.yml
idx: 4733, file[size:248]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/issue241.yml
idx: 4734, file[size:554]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/issue409.yml
idx: 4735, file[size:156373]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/issue570.json
idx: 4737, file[size:341]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/issue638/test1.yaml
idx: 4738, file[size:257]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/issue638/test2.yaml
idx: 4740, file[size:70]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/issue652/definitions.yml
idx: 4742, file[size:131]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/issue652/nested/schema.yml
idx: 4743, file[size:222]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/issue697.yml
idx: 4744, file[size:1199]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/issue753.yml
idx: 4745, file[size:213]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/issue794.yml
idx: 4746, file[size:275810]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/issue796.yml
idx: 4748, file[size:50]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/issue831/path.yml
idx: 4749, file[size:511]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/issue831/testref.internalizepath.openapi.yml
idx: 4750, file[size:1261]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/issue831/testref.internalizepath.openapi.yml.internalized.yml
idx: 4751, file[size:5232]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/link-example.yaml
idx: 4752, file[size:42601]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/lxkns.yaml
idx: 4753, file[size:125]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/main.yaml
idx: 4754, file[size:295]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/my-openapi.json
idx: 4755, file[size:615]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/my-other-openapi.json
idx: 4757, file[size:1341]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/nesteddir/nestedcomponents.openapi.json
idx: 4758, file[size:968]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/nesteddir/nestedcomponentsref.openapi.json
idx: 4759, file[size:1545273]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/oai_v3_stoplight.json
idx: 4760, file[size:203]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/pathref.openapi.yml
idx: 4763, file[size:26]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/recursiveRef/components/Bar.yml
idx: 4764, file[size:81]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/recursiveRef/components/Cat.yml
idx: 4766, file[size:84]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/recursiveRef/components/Foo/Foo2.yml
idx: 4767, file[size:81]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/recursiveRef/components/Foo.yml
idx: 4769, file[size:33]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/recursiveRef/components/models/error.yaml
idx: 4770, file[size:1560]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/recursiveRef/issue615.yml
idx: 4771, file[size:730]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/recursiveRef/openapi.yml
idx: 4772, file[size:2245]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/recursiveRef/openapi.yml.internalized.yml
idx: 4774, file[size:50]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/recursiveRef/parameters/number.yml
idx: 4776, file[size:354]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/recursiveRef/paths/foo.yml
idx: 4779, file[size:175]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/refInLocalRef/messages/data.json
idx: 4780, file[size:117]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/refInLocalRef/messages/dataPart.json
idx: 4781, file[size:158]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/refInLocalRef/messages/request.json
idx: 4782, file[size:113]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/refInLocalRef/messages/response.json
idx: 4783, file[size:958]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/refInLocalRef/openapi.json
idx: 4786, file[size:175]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/refInLocalRefInParentsSubdir/messages/data.json
idx: 4787, file[size:117]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/refInLocalRefInParentsSubdir/messages/dataPart.json
idx: 4788, file[size:158]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/refInLocalRefInParentsSubdir/messages/request.json
idx: 4789, file[size:113]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/refInLocalRefInParentsSubdir/messages/response.json
idx: 4791, file[size:967]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/refInLocalRefInParentsSubdir/spec/openapi.json
idx: 4794, file[size:74]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/refInRef/messages/definitions.json
idx: 4795, file[size:185]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/refInRef/messages/request.json
idx: 4796, file[size:113]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/refInRef/messages/response.json
idx: 4797, file[size:701]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/refInRef/openapi.json
idx: 4800, file[size:2959]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/refInRefInProperty/common-data-objects/problem-details-0.0.1.schema.json
idx: 4802, file[size:1785]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/refInRefInProperty/components/errors.yaml
idx: 4803, file[size:786]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/refInRefInProperty/openapi.yaml
idx: 4805, file[size:77]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/relativeDocs/CustomTestExample.yml
idx: 4806, file[size:24]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/relativeDocs/CustomTestHeader.yml
idx: 4807, file[size:36]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/relativeDocs/CustomTestParameter.yml
idx: 4808, file[size:316]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/relativeDocs/CustomTestPath.yml
idx: 4809, file[size:28]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/relativeDocs/CustomTestRequestBody.yml
idx: 4810, file[size:24]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/relativeDocs/CustomTestResponse.yml
idx: 4811, file[size:12]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/relativeDocs/CustomTestSchema.yml
idx: 4812, file[size:24]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/relativeDocs/CustomTestSecurityScheme.yml
idx: 4814, file[size:158]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/relativeDocs/openapi/openapi.yml
idx: 4817, file[size:110]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/relativeDocs/openapi/responses/custom/CustomTestResponse.yml
idx: 4819, file[size:32]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/relativeDocsUseDocumentPath/CustomTestExample.yml
idx: 4820, file[size:20]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/relativeDocsUseDocumentPath/CustomTestHeader.yml
idx: 4821, file[size:21]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/relativeDocsUseDocumentPath/CustomTestHeader1.yml
idx: 4822, file[size:31]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/relativeDocsUseDocumentPath/CustomTestHeader1bis.yml
idx: 4823, file[size:21]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/relativeDocsUseDocumentPath/CustomTestHeader2.yml
idx: 4824, file[size:31]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/relativeDocsUseDocumentPath/CustomTestHeader2bis.yml
idx: 4825, file[size:36]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/relativeDocsUseDocumentPath/CustomTestParameter.yml
idx: 4826, file[size:28]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/relativeDocsUseDocumentPath/CustomTestRequestBody.yml
idx: 4827, file[size:24]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/relativeDocsUseDocumentPath/CustomTestResponse.yml
idx: 4828, file[size:12]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/relativeDocsUseDocumentPath/CustomTestSchema.yml
idx: 4830, file[size:212]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/relativeDocsUseDocumentPath/openapi/openapi.yml
idx: 4833, file[size:651]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/relativeDocsUseDocumentPath/openapi/paths/nesteddir/CustomTestPath.yml
idx: 4835, file[size:698]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/relativeDocsUseDocumentPath/openapi/paths/nesteddir/morenested/CustomTestPath.yml
idx: 4838, file[size:253]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/relativeDocsUseDocumentPath/openapi/responses/nesteddir/CustomTestResponse.yml
idx: 4839, file[size:1208]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/schema618.yml
idx: 4840, file[size:60]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/singleresponse.openapi.json
idx: 4841, file[size:54]: /tmp/ablation-scratch-removed/scratch-orig-check/common/openapi/openapi3/testdata/singleresponse.openapi.yml

[info] total scanned: 70565, matched: 200
``````````

## STDERR

(empty)
