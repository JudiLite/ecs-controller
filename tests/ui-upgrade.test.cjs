'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');

const rootDir = path.join(__dirname, '..');
const template = fs.readFileSync(path.join(rootDir, 'template.html'), 'utf8');
const css = fs.readFileSync(path.join(rootDir, 'static/app.css'), 'utf8');

test('dead echarts bundle is removed and Google Fonts external links are gone', () => {
    assert.equal(fs.existsSync(path.join(rootDir, 'static/echarts.min.js')), false);
    assert.ok(!template.includes('fonts.googleapis.com'));
    assert.ok(!template.includes('fonts.gstatic.com'));
    assert.ok(template.includes('static/app.css?v=__ASSET_VERSION__'));
    assert.ok(!template.includes('<style>'));
});

test('CSS defines refined dark tokens, privacy mask, Hero Bento, and nowrap summary labels', () => {
    assert.ok(css.includes('--canvas: #090d12'));
    assert.ok(css.includes('[data-privacy="masked"] .privacy-sensitive'));
    assert.ok(css.includes('.hero-bento'));
    assert.match(css, /\.summary-list div > span\s*\{[^}]*white-space:\s*nowrap/);
    assert.ok(css.includes('.history-svg'));
});

test('fork admin username is preserved in login, first-run setup and security settings', () => {
    assert.ok(template.includes('v-model.trim="usernameInput"'), 'login should ask for the admin username');
    assert.ok(template.includes('v-model.trim="setupData.admin_username"'), 'first-run setup should ask for the admin username');
    assert.ok(template.includes('v-model.trim="config.admin_username"'), 'security settings should allow changing the admin username');
    assert.ok(template.includes("body: JSON.stringify({ username: usernameInput.value.trim(), password: passwordInput.value })"), 'login should submit username and password');
    assert.ok(template.includes('admin_username: String(source.admin_username || \'\').trim()'), 'settings snapshot should track admin username changes');
});

test('template includes theme switcher, privacy toggle, Top-Nav, Hero Bento, unified workbench, IP copy, and SVG history', () => {
    assert.ok(template.includes("ecs_theme_mode"));
    assert.ok(template.includes("ecs_privacy_mode"));
    assert.ok(template.includes('cycleThemeMode'));
    assert.ok(template.includes('togglePrivacyMode'));
    assert.ok(template.includes('class="glass-panel top-nav"'));
    assert.ok(template.includes('class="glass-panel hero-bento"'));
    assert.ok(template.includes('class="hero-trend"'));
    assert.ok(template.includes('class="glass-panel instances-bento"'));
    assert.ok(template.includes('class="inst-table"'));
    assert.ok(template.includes('inst-card-grid'));
    assert.ok(template.includes('instanceOverview'));
    assert.ok(template.includes('instanceViewMode'));
    assert.ok(template.includes('copyCredential(item.publicIp)'));
    assert.ok(template.includes('copyCredential(inst.publicIp)'));
    assert.ok(template.includes('openTrafficHistory'));
    assert.ok(template.includes('action=get_history'));
    assert.ok(template.includes('historyChart'));
    assert.ok(!/<app-select\b(?:[^"'>]|"[^"]*"|'[^']*')*\/>/.test(template), 'self-closing app-select breaks HTML5 DOM parsing');
    assert.ok(!/<time-picker\b(?:[^"'>]|"[^"]*"|'[^']*')*\/>/.test(template), 'self-closing time-picker breaks HTML5 DOM parsing');
    assert.ok(template.includes("currentSettingsTab === 'about'"), 'about should be rendered inside system settings');
    assert.ok(!template.includes("currentMenu === 'about'"), 'about should not have a standalone top-level menu view');
    assert.ok(!/\.mobile-bottom-nav\s*\{[^}]*repeat\(5,\s*minmax/.test(css), 'mobile bottom nav should adapt to item count instead of hardcoding 5 columns');
    assert.ok(template.includes('traffic_warnings'), 'settings should expose multi-level traffic warnings');
    assert.ok(template.includes('soft_fuse_eip') && template.includes('soft_fuse_sg'), 'settings should expose soft-fuse actions');
    assert.ok(template.includes("currentNotifyTab === 'bark'") && template.includes('sendTestBark'), 'notifications should include Bark tab');
    assert.ok(template.includes('openEipSwapModal') && template.includes('confirmEipSwapAction') && template.includes('rollbackEipSwapAction'), 'instances should support lossless EIP swap confirmation/rollback');
    assert.ok(template.includes('openWindowModal') && template.includes('save_instance_window'), 'instances should expose per-instance run window modal');
    assert.ok(template.includes('createNewApiKey') && template.includes('/api/v1/widget/summary'), 'security settings should expose read-only API keys');
    assert.ok(template.includes('runRemoteBackupNow') && template.includes('RemoteBackup'), 'backup settings should expose scheduled remote backup');
    assert.ok(template.includes('hero-forecast-banner'), 'dashboard should include standalone overrun forecast banner');
    assert.ok(template.includes("heroHistoryRange = '7d'"), 'dashboard trend should support 7d range');
    assert.ok(template.includes('openInstanceDetail') && template.includes('showInstanceDetailModal'), 'dashboard should include instance detail modal');
    assert.ok(template.includes('oldestSampleText'), 'instance list should show oldest sample freshness time');
    assert.ok(template.includes('今日出站') && template.includes('昨日出站') && template.includes('最少保护余量') && template.includes('日均可用合计'), 'hero metrics should show traffic decision KPIs');
    assert.ok(template.includes('inst-progress-threshold'), 'instance traffic bars should show protection threshold marker');
    assert.ok(template.includes("currentMenu === 'groups'") && template.includes('openCreateRotationGroup'), 'rotation groups should remain available in the merged UI');
    assert.ok(template.includes('const usedByGroup = (config.value.RotationGroups || [])') && template.includes('该账号下的实例仍在分组'), 'removing an account used by a rotation group should be blocked in the UI');
    assert.ok(template.includes('ecsCreateDraft.billingMode') && template.includes('ecsCreateDraft.imageId') && template.includes('ecsCreateDraft.zoneId'), 'ECS creation should restore billing mode, image and zone selection');
    assert.ok(template.includes('action=get_ecs_images') && template.includes('action=get_ecs_disk_options') && template.includes('ecsCreateDraft.scheduleEnabled') && template.includes('ecsCreateDraft.stoppedMode'), 'ECS creation should restore fork preflight and scheduling flow');
    assert.ok(css.includes('.create-schedule-card') && css.includes('.create-schedule-toggle'), 'create scheduling styles should be present');
    assert.ok(template.includes('openInstanceScheduleModal') && template.includes('save_instance_schedule') && template.includes('showInstanceScheduleModal'), 'per-instance schedule settings should remain available');
    assert.ok(template.includes('saveInstanceSchedule') && template.includes('instanceScheduleDraft.stoppedMode'), 'per-instance schedule should save start/stop times and stopped mode');
    assert.ok(template.includes("currentMenu === 'runtime'") && template.includes('get_runtime_status'), 'runtime status should remain available in the merged UI');
    assert.ok(template.includes("currentAccountTab === 'billing'") && template.includes('fetchBillingAnalysis'), 'billing analysis should remain available in the merged UI');
    assert.ok(template.includes("validLogTabs = ['action', 'heartbeat', 'audit']"), 'audit log tab should remain available');
    assert.ok(template.includes('viewInitialCredential') && template.includes('get_instance_initial_credential'), 'initial credential retrieval should remain available');
    assert.ok(template.includes('eipSwapKeepOld = ref(false)'), 'old EIP should be released by default');
    const canReplaceIpSource = (template.match(/const canReplaceIp = [\s\S]*?\n\s*};/) || [''])[0];
    assert.ok(canReplaceIpSource.includes('publicIpMode') && canReplaceIpSource.includes('eipAllocationId') && !canReplaceIpSource.includes('eipManaged'), 'manually bound and unmanaged EIPs should be replaceable');
    assert.ok(template.includes('showEipSwapModal && eipSwapTarget') && template.includes('class="account-modal-overlay modal-top"'), 'nested EIP modal should render above instance detail');
    assert.ok(css.includes('.account-modal-overlay.modal-top') && css.includes('z-index: 70'), 'nested modals should have a higher stacking layer');
    assert.ok(!template.includes('MNS 消息同步频率') && !template.includes('mns_sync_interval'), 'runtime settings should not expose the removed MNS sync interval');
    assert.ok(!template.includes('about-donation-card') && !template.includes('打赏支持'), 'about settings should not include the donation card');
    assert.ok(!css.includes('about-donation-card'), 'donation card styles should be removed');
    assert.ok(template.includes('updateInfo.value.package_available') && !template.includes('image_available'), 'online update availability should follow the release package flag');
    assert.ok(!template.includes('预构建 Docker 镜像') && !template.includes('Docker 镜像尚未发布'), 'online update UI should describe release packages instead of Docker images');
});
