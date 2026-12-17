# Tool Call Report: find_file

## Basic Info

- **Tool**: find_file
- **Task**: 1-1-1
- **Call ID**: 3KckLt6Qtkbm4ciw3yz5SX4Nfqd

## Parameters

Parameter generation took **2.78s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "find_file",
  "params": {
    "dir": "/tmp",
    "pattern": "*",
    "max": 200,
    "exclude": ".ICE-unix,.Test-unix,.X11-unix,.XIM-unix,.font-unix,.org.chromium.Chromium.*",
    "include-ext": "php",
    "type": "f"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
dir: /tmp
exclude: .ICE-unix,.Test-unix,.X11-unix,.XIM-unix,.font-unix,.org.chromium.Chromium.*
exclude-ext: ""
include: ""
include-ext: php
max: 200
pattern: '*'
type: f
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] Find files in: /tmp, pattern: *, pattern-type: 
[info] idx: 5419, file[size:1184]: /tmp/ablation-scratch-removed/scratch-orig-check/common/sfweb/templates/php/cwe-502-unserialize.php
idx: 5420, file[size:226]: /tmp/ablation-scratch-removed/scratch-orig-check/common/sfweb/templates/php/cwe-611-xxe.php
idx: 5421, file[size:854]: /tmp/ablation-scratch-removed/scratch-orig-check/common/sfweb/templates/php/cwe-73-unfiltered-file-or-path.php
idx: 5422, file[size:448]: /tmp/ablation-scratch-removed/scratch-orig-check/common/sfweb/templates/php/cwe-77-common-injection.php
idx: 5423, file[size:542]: /tmp/ablation-scratch-removed/scratch-orig-check/common/sfweb/templates/php/cwe-78-os-command-injection.php
idx: 5424, file[size:434]: /tmp/ablation-scratch-removed/scratch-orig-check/common/sfweb/templates/php/cwe-79-xss.php
idx: 5425, file[size:436]: /tmp/ablation-scratch-removed/scratch-orig-check/common/sfweb/templates/php/cwe-89-sql-injection.php
idx: 5426, file[size:521]: /tmp/ablation-scratch-removed/scratch-orig-check/common/sfweb/templates/php/cwe-90-ldap-injection.php
idx: 5427, file[size:0]: /tmp/ablation-scratch-removed/scratch-orig-check/common/sfweb/templates/php/example.php
idx: 7798, file[size:1701]: /tmp/ablation-scratch-removed/scratch-orig-check/common/wsm/payloads/behinder/static/BasicInfoGo.php
idx: 7801, file[size:5123]: /tmp/ablation-scratch-removed/scratch-orig-check/common/wsm/payloads/behinder/static/CmdGo.php
idx: 7804, file[size:6380]: /tmp/ablation-scratch-removed/scratch-orig-check/common/wsm/payloads/behinder/static/DatabaseGo.php
idx: 7807, file[size:225]: /tmp/ablation-scratch-removed/scratch-orig-check/common/wsm/payloads/behinder/static/EchoGo.php
idx: 7810, file[size:220340]: /tmp/ablation-scratch-removed/scratch-orig-check/common/wsm/payloads/behinder/static/FileOperationGo.php
idx: 8905, file[size:26766]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/bolt/src__Storage__Mapping__MetadataDriver.php
idx: 8907, file[size:28844]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/cms/src__Assets__Asset.php
idx: 8908, file[size:21879]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/cms/src__Auth__UserTags.php
idx: 8909, file[size:58593]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/cms/src__Dictionaries__Countries.php
idx: 8910, file[size:27555]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/cms/src__Entries__Collection.php
idx: 8911, file[size:32629]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/cms/src__Entries__Entry.php
idx: 8912, file[size:23746]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/cms/src__Fields__Blueprint.php
idx: 8913, file[size:31441]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/cms/src__Fieldtypes__Bard.php
idx: 8914, file[size:32590]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/cms/src__Http__Controllers__CP__Collections__CollectionsController.php
idx: 8915, file[size:86458]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/cms/src__Modifiers__CoreModifiers.php
idx: 8916, file[size:24436]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/cms/src__Providers__AddonServiceProvider.php
idx: 8917, file[size:110082]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/cms/src__View__Antlers__Language__Runtime__NodeProcessor.php
idx: 8918, file[size:81653]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/cms/tests__Antlers__Runtime__TemplateTest.php
idx: 8919, file[size:35605]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/cms/tests__Assets__AssetContainerTest.php
idx: 8920, file[size:113026]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/cms/tests__Assets__AssetTest.php
idx: 8921, file[size:30925]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/cms/tests__CP__Navigation__NavPreferencesNormalizerTest.php
idx: 8922, file[size:75888]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/cms/tests__CP__Navigation__NavPreferencesTest.php
idx: 8923, file[size:40936]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/cms/tests__Data__Entries__CollectionTest.php
idx: 8924, file[size:108717]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/cms/tests__Data__Entries__EntryTest.php
idx: 8925, file[size:36784]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/cms/tests__Data__Taxonomies__TermQueryBuilderTest.php
idx: 8926, file[size:60267]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/cms/tests__Fields__BlueprintTest.php
idx: 8927, file[size:36346]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/cms/tests__FrontendTest.php
idx: 8928, file[size:79223]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/cms/tests__Listeners__UpdateAssetReferencesTest.php
idx: 8929, file[size:22815]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/cms/tests__StarterKits__InitTest.php
idx: 8930, file[size:69169]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/cms/tests__StarterKits__InstallTest.php
idx: 8931, file[size:67120]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/cms/tests__Support__Concerns__TestsIlluminateArr.php
idx: 8932, file[size:91311]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/cms/tests__Support__Concerns__TestsIlluminateStr.php
idx: 8933, file[size:28518]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/cms/tests__Tags__Collection__EntriesTest.php
idx: 8935, file[size:95573]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/filament/docs-assets__app__app__Livewire__TablesDemo.php
idx: 8936, file[size:31053]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/filament/packages__actions__src__Action.php
idx: 8937, file[size:24276]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/filament/packages__actions__src__ActionGroup.php
idx: 8938, file[size:21842]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/filament/packages__actions__src__Concerns__CanExportRecords.php
idx: 8939, file[size:27237]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/filament/packages__actions__src__Concerns__InteractsWithActions.php
idx: 8940, file[size:24546]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/filament/packages__actions__src__ImportAction.php
idx: 8941, file[size:35215]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/filament/packages__forms__src__Components__Builder.php
idx: 8942, file[size:35022]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/filament/packages__forms__src__Components__Concerns__CanBeValidated.php
idx: 8943, file[size:28736]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/filament/packages__forms__src__Components__ModalTableSelect.php
idx: 8944, file[size:58860]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/filament/packages__forms__src__Components__Select.php
idx: 8945, file[size:23063]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/filament/packages__infolists__src__Components__TextEntry.php
idx: 8946, file[size:25954]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/filament/packages__panels__src__Commands__MakePageCommand.php
idx: 8947, file[size:21724]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/filament/packages__panels__src__Commands__MakeRelationManagerCommand.php
idx: 8948, file[size:35180]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/filament/packages__tables__src__Columns__SelectColumn.php
idx: 8949, file[size:72230]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/filament/tests__src__Forms__Components__SelectTest.php
idx: 8950, file[size:30398]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/filament/tests__src__Panels__Commands__MakeResourceCommandTest.php
idx: 8951, file[size:65979]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/filament/tests__src__Tables__ColumnTest.php
idx: 8952, file[size:143773]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/filament/tests__src__Tables__Filters__QueryBuilderTest.php
idx: 8953, file[size:22869]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/filament/tests__src__Tables__Filters__SelectFilterTest.php
idx: 8955, file[size:34739]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/grav/system__src__Grav__Common__Debugger.php
idx: 8956, file[size:26652]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/grav/system__src__Grav__Common__Grav.php
idx: 8957, file[size:86607]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/grav/system__src__Grav__Common__Page__Page.php
idx: 8958, file[size:71475]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/grav/system__src__Grav__Common__Page__Pages.php
idx: 8959, file[size:52659]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/grav/system__src__Grav__Common__Twig__Extension__GravExtension.php
idx: 8960, file[size:66488]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/grav/system__src__Grav__Common__Utils.php
idx: 8961, file[size:24519]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/grav/system__src__Grav__Console__Gpm__InstallCommand.php
idx: 8962, file[size:26801]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/grav/system__src__Grav__Framework__Flex__FlexIndex.php
idx: 8963, file[size:36719]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/grav/system__src__Grav__Framework__Flex__FlexObject.php
idx: 8964, file[size:108534]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/legacy_pinyin_payload.php
idx: 8965, file[size:114213]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/legacy_qrcode_payload.php
idx: 8967, file[size:33922]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/pfsense/diag_packet_capture.php
idx: 8969, file[size:83112]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/pfsense/firewall_rules_edit.php
idx: 8973, file[size:42930]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/pfsense/pkg_edit.php
idx: 8977, file[size:57863]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/pfsense/services_captiveportal.php
idx: 8979, file[size:27216]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/pfsense/status_dhcpv6_leases.php
idx: 8980, file[size:26638]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/pfsense/status_logs_settings.php
idx: 8983, file[size:25976]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/pfsense/system_information.widget.php
idx: 8986, file[size:29651]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/pfsense/wizard.php
idx: 8988, file[size:135730]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/prestashop/classes__Tools.php
idx: 8989, file[size:173353]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/prestashop/classes__controller__AdminController.php
idx: 8990, file[size:140852]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/prestashop/classes__module__Module.php
idx: 8991, file[size:21346]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/prestashop/src__Adapter__MailTemplate__MailPreviewVariablesBuilder.php
idx: 8992, file[size:45890]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/prestashop/src__PrestaShopBundle__Install__Install.php
idx: 8993, file[size:21888]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/prestashop/tests__Integration__Behaviour__Features__Context__CommonFeatureContext.php
idx: 8994, file[size:21801]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/prestashop/tests__Integration__Behaviour__Features__Context__Domain__Carrier__CarrierFeatureContext.php
idx: 8995, file[size:47897]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/prestashop/tests__Integration__Behaviour__Features__Context__Domain__CartFeatureContext.php
idx: 8996, file[size:40700]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/prestashop/tests__Integration__Behaviour__Features__Context__Domain__Discount__DiscountFeatureContext.php
idx: 8997, file[size:84237]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/prestashop/tests__Integration__Behaviour__Features__Context__Domain__OrderFeatureContext.php
idx: 8999, file[size:203740]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/qloapps/classes__controller__AdminController.php
idx: 9000, file[size:194221]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/qloapps/controllers__admin__AdminImportController.php
idx: 9001, file[size:219117]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/qloapps/controllers__admin__AdminNormalProductsController.php
idx: 9002, file[size:466151]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/qloapps/controllers__admin__AdminOrdersController.php
idx: 9003, file[size:274848]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/qloapps/controllers__admin__AdminProductsController.php
idx: 9004, file[size:129086]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/qloapps/tools__smarty__sysplugins__smarty_internal_templateparser.php
idx: 9005, file[size:907129]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/qloapps/tools__tcpdf__tcpdf.php
idx: 9007, file[size:90547]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/large/twill/src__Http__Controllers__Admin__ModuleController.php
idx: 9014, file[size:48037]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/smtp-demo.php
idx: 9018, file[size:449]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/anoymousClass.php
idx: 9019, file[size:323]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/array.php
idx: 9020, file[size:739]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/arrayDestruction.php
idx: 9021, file[size:101]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/arrowFunction.php
idx: 9022, file[size:121]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/aspTags.php
idx: 9023, file[size:136]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/attribute.php
idx: 9025, file[size:1625]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/bolt/app__bootstrap.php
idx: 9026, file[size:141]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/callables.php
idx: 9028, file[size:170]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/classConstVisibility.php
idx: 9029, file[size:170]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/classConstructor.php
idx: 9030, file[size:124]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/classMethod.php
idx: 9031, file[size:65]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/classPropType.php
idx: 9032, file[size:2296]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/clone_expression.php
idx: 9034, file[size:254]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/cms/resources__views__extend__scaffolding__blade__fieldtypes__code.php
idx: 9035, file[size:3847]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/cms/src__CP__Breadcrumbs__Breadcrumbs.php
idx: 9036, file[size:10097]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/cms/src__Console__Processes__Composer.php
idx: 9037, file[size:18960]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/cms/src__Fieldtypes__Entries.php
idx: 9038, file[size:19136]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/cms/src__Fieldtypes__Terms.php
idx: 9039, file[size:741]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/cms/src__Http__Controllers__API__GlobalsController.php
idx: 9040, file[size:18722]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/cms/src__Http__Controllers__CP__Collections__EntriesController.php
idx: 9041, file[size:6446]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/cms/src__UpdateScripts__MigrateSitesConfigToYaml.php
idx: 9042, file[size:4045]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/cms/tests__Antlers__Runtime__MethodStyleModifiersTest.php
idx: 9043, file[size:2770]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/cms/tests__Antlers__Runtime__OnceTest.php
idx: 9044, file[size:15053]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/cms/tests__Composer__ComposerTest.php
idx: 9045, file[size:5837]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/cms/tests__Console__Commands__ProEnableTest.php
idx: 9046, file[size:6376]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/cms/tests__Console__Commands__SetupCpViteTest.php
idx: 9047, file[size:4341]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/cms/tests__Fakes__Composer__FakeComposer.php
idx: 9048, file[size:19658]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/cms/tests__Tags__Concerns__RendersFormsTest.php
idx: 9049, file[size:10940]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/cms/tests__UpdateScripts__MigrateSitesConfigToYamlTest.php
idx: 9050, file[size:215]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/colors.php
idx: 9052, file[size:141]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/contructorPropertyPromotion.php
idx: 9053, file[size:105]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/datetime.php
idx: 9054, file[size:2537]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/db.php
idx: 9055, file[size:135]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/declareTest.php
idx: 9056, file[size:3136]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/deepConcatanation.php
idx: 9057, file[size:54]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/dowhile.php
idx: 9058, file[size:1490]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/dvwa_token.php
idx: 9059, file[size:1412]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/dvwa_weak_id.php
idx: 9060, file[size:2412]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/dvwa_xss_d.php
idx: 9061, file[size:286]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/enum.php
idx: 9063, file[size:14311]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/filament/packages__panels__src__Resources__RelationManagers__RelationManager.php
idx: 9064, file[size:2034]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/filament/packages__panels__src__Resources__Resource__Concerns__HasConfiguration.php
idx: 9065, file[size:13177]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/filament/packages__schemas__src__Components__Concerns__EntanglesStateWithSingularRelationship.php
idx: 9066, file[size:8880]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/filament/packages__schemas__src__Components__Section.php
idx: 9067, file[size:8614]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/filament/tests__src__Panels__Commands__MakeRelationManagerCommandTest.php
idx: 9068, file[size:74]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/for.php
idx: 9069, file[size:90]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/foreach.php
idx: 9070, file[size:28]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/functionComma.php
idx: 9071, file[size:162]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/generatorReturn.php
idx: 9073, file[size:1996]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/grav/index.php
idx: 9074, file[size:14394]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/grav/system__src__Grav__Common__Config__Setup.php
idx: 9075, file[size:2993]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/grav/system__src__Grav__Common__HTTP__Response.php
idx: 9076, file[size:13267]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/grav/system__src__Grav__Common__Plugin.php
idx: 9077, file[size:13359]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/grav/system__src__Grav__Common__Processors__InitializeProcessor.php
idx: 9078, file[size:5310]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/grav/system__src__Grav__Common__Service__AccountsServiceProvider.php
idx: 9079, file[size:4811]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/grav/system__src__Grav__Common__Service__PagesServiceProvider.php
idx: 9080, file[size:12904]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/grav/system__src__Grav__Common__Themes.php
idx: 9081, file[size:11963]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/grav/system__src__Grav__Installer__Install.php
idx: 9082, file[size:11668]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/grav/system__src__Grav__Installer__YamlUpdater.php
idx: 9083, file[size:877]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/grav/system__src__Grav__Installer__updates__1.7.0_2020-11-20_1.php
idx: 9084, file[size:1868]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/grav/tests__phpstan__plugins-bootstrap.php
idx: 9086, file[size:17344]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/grav_slow/system__src__Grav__Common__Page__Collection.php
idx: 9087, file[size:20105]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/grav_slow/system__src__Grav__Framework__Flex__FlexCollection.php
idx: 9088, file[size:202]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/groupUse.php
idx: 9089, file[size:32]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/hello.php
idx: 9090, file[size:139]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/heredoc.php
idx: 9092, file[size:616]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/identifiers.php
idx: 9093, file[size:48]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/if.php
idx: 9094, file[size:42]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/if2.php
idx: 9096, file[size:14]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/include/aa.php
idx: 9097, file[size:79]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/include/include.php
idx: 9099, file[size:25]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/include/innerinclude/2.php
idx: 9100, file[size:14]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/include/innerinclude/aa.php
idx: 9102, file[size:1008]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/joomla-cms/modules__mod_custom__src__Dispatcher__Dispatcher.php
idx: 9103, file[size:439]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/listKey.php
idx: 9104, file[size:84]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/matchExpression.php
idx: 9105, file[size:40]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/math.php
idx: 9106, file[size:44]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/misc.php
idx: 9107, file[size:119]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/multiCatch.php
idx: 9108, file[size:732]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/mysql.php
idx: 9109, file[size:59]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/namedArguments.php
idx: 9110, file[size:140]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/nullCoalescing.php
idx: 9111, file[size:264]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/nullableType.php
idx: 9112, file[size:450]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/numericLiterals.php
idx: 9113, file[size:313]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/numericScale.php
idx: 9115, file[size:1714]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/pfsense/SelectInputCombo.class.php
idx: 9116, file[size:9369]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/pfsense/diag_confbak.php
idx: 9117, file[size:13975]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/pfsense/functions.inc.php
idx: 9119, file[size:5756]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/pfsense/smart_status.widget.php
idx: 9120, file[size:19447]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/pfsense/status_dhcp_leases.php
idx: 9121, file[size:7855]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/pfsense/status_logs_filter_summary.php
idx: 9123, file[size:583]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/php-js-php.php
idx: 9125, file[size:3259]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/prestashop/classes__Chart.php
idx: 9126, file[size:3993]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/prestashop/install-dev__classes__session.php
idx: 9127, file[size:738]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/prestashop/src__Core__Domain__Cart__CartStatus.php
idx: 9128, file[size:4162]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/prestashop/src__Core__Domain__Shop__ValueObject__ShopConstraint.php
idx: 9129, file[size:5241]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/prestashop/src__PrestaShopBundle__Entity__ApiClient.php
idx: 9130, file[size:3546]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/prestashop/src__PrestaShopBundle__Form__Admin__Type__CountryChoiceType.php
idx: 9131, file[size:3625]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/prestashop/webservice__dispatcher.php
idx: 9133, file[size:11972]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/qloapps/tools__mailer__symfony__event-dispatcher__Debug__TraceableEventDispatcher.php
idx: 9134, file[size:4599]: /tmp/ablation-scratch-removed/scratch-orig-check/common/yak/php/tests/syntax/qloapps/tools__mailer__symfony__event-dispatcher__Debug__WrappedListener.php

[info] total scanned: 70559, matched: 200
``````````

## STDERR

(empty)
