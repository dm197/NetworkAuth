using System;
using System.Text.Encodings.Web;
using System.Text.Json;
using System.Threading.Tasks;
using System.Windows;
using System.Windows.Controls;
using System.Windows.Threading;
using NetworkAuthSDK;

namespace NetworkAuthUI
{
    public partial class MainWindow : Window
    {
        private NetworkAuthClient? _client;
        private DispatcherTimer? _heartbeatTimer;
        private string _machineCode = "";

        private static readonly JsonSerializerOptions JsonOpts = new JsonSerializerOptions
        {
            WriteIndented = true,
            Encoder = JavaScriptEncoder.UnsafeRelaxedJsonEscaping
        };

        public MainWindow()
        {
            InitializeComponent();
        }

        private void Window_Loaded(object sender, RoutedEventArgs e)
        {
            _machineCode = "UI-MC-" + Guid.NewGuid().ToString("N").Substring(0, 8);
            txtMachineCode.Text = _machineCode;
            Log("窗口已加载，请点击「初始化客户端」开始。");
        }

        // ==================== 辅助方法 ====================

        private void Log(string msg)
        {
            Dispatcher.Invoke(() =>
            {
                txtLog.AppendText($"[{DateTime.Now:HH:mm:ss}] {msg}\n");
                txtLog.ScrollToEnd();
            });
        }

        private void LogResult(string apiName, JsonElement result)
        {
            string json = JsonSerializer.Serialize(result, JsonOpts);
            Log($"[OK] {apiName}:\n{json}");
        }

        private void LogError(string apiName, Exception ex)
        {
            Log($"[FAIL] {apiName}: {ex.Message}");
        }

        private static string GetProp(JsonElement el, string name)
        {
            if (el.ValueKind == JsonValueKind.Object && el.TryGetProperty(name, out var prop))
            {
                return prop.ValueKind switch
                {
                    JsonValueKind.String => prop.GetString() ?? "",
                    JsonValueKind.Number => prop.GetRawText(),
                    JsonValueKind.True => "true",
                    JsonValueKind.False => "false",
                    JsonValueKind.Null => "null",
                    _ => prop.GetRawText()
                };
            }
            return "N/A";
        }

        private void UpdateLoginStatus(string username, string expiry, string token)
        {
            Dispatcher.Invoke(() =>
            {
                txtStatus.Text = string.IsNullOrEmpty(token) ? "未登录" : "已登录";
                txtStatus.Foreground = string.IsNullOrEmpty(token)
                    ? new System.Windows.Media.SolidColorBrush(System.Windows.Media.Color.FromRgb(0x99, 0x99, 0x99))
                    : new System.Windows.Media.SolidColorBrush(System.Windows.Media.Color.FromRgb(0x67, 0xC2, 0x3A));
                txtUsername.Text = string.IsNullOrEmpty(username) ? "-" : username;
                txtExpiry.Text = string.IsNullOrEmpty(expiry) ? "-" : expiry;
                txtToken.Text = string.IsNullOrEmpty(token) ? "无" : token.Length > 50 ? token.Substring(0, 50) + "..." : token;
            });
        }

        private async Task RunApi(string apiName, Func<Task<JsonElement>> apiCall, System.Windows.Controls.TextBox resultBox)
        {
            if (_client == null)
            {
                MessageBox.Show("请先点击「初始化客户端」", "提示");
                return;
            }
            try
            {
                Log($">>> {apiName} 开始...");
                var result = await apiCall();
                LogResult(apiName, result);
                if (resultBox != null)
                {
                    string json = JsonSerializer.Serialize(result, JsonOpts);
                    resultBox.Text = json;
                }
            }
            catch (Exception ex)
            {
                LogError(apiName, ex);
                if (resultBox != null)
                    resultBox.Text = $"错误: {ex.Message}";
            }
        }

        // ==================== 初始化 ====================

        private async void BtnInit_Click(object sender, RoutedEventArgs e)
        {
            try
            {
                int algo = cmbAlgorithm.SelectedIndex;

                // 根据算法校验密钥
                if (algo == 1 && string.IsNullOrWhiteSpace(txtAesKey.Text))
                {
                    MessageBox.Show("AES-256-GCM 模式需要填写 AES 密钥", "提示");
                    return;
                }
                if (algo == 2 && string.IsNullOrWhiteSpace(txtChacha20Key.Text))
                {
                    MessageBox.Show("ChaCha20-Poly1305 模式需要填写 ChaCha20 密钥", "提示");
                    return;
                }

                _client = new NetworkAuthClient(
                    txtServerUrl.Text,
                    txtAppUuid.Text,
                    txtAppSecret.Text,
                    txtAesKey.Text,
                    txtChacha20Key.Text,
                    algorithm: algo
                );
                Log($"客户端已初始化: 服务器={txtServerUrl.Text}, 算法={cmbAlgorithm.Text}");
                Log("正在获取公告验证连接...");
                var result = await _client.GetBulletinAsync();
                LogResult("获取公告", result);
                UpdateLoginStatus("", "", "");
                txtStatus.Text = "已连接";
                txtStatus.Foreground = new System.Windows.Media.SolidColorBrush(System.Windows.Media.Color.FromRgb(0x40, 0x9E, 0xFF));
                txtBulletinResult.Text = JsonSerializer.Serialize(result, JsonOpts);
            }
            catch (Exception ex)
            {
                LogError("初始化", ex);
                MessageBox.Show($"初始化失败: {ex.Message}", "错误");
            }
        }

        // ==================== 公告与版本 ====================

        private async void BtnBulletin_Click(object sender, RoutedEventArgs e)
            => await RunApi("获取程序公告", () => _client!.GetBulletinAsync(), txtBulletinResult);

        private async void BtnUpdateInfo_Click(object sender, RoutedEventArgs e)
            => await RunApi("获取更新地址", () => _client!.GetUpdateInfoAsync(), txtBulletinResult);

        private async void BtnCheckVersion_Click(object sender, RoutedEventArgs e)
            => await RunApi("检测版本更新", () => _client!.CheckVersionAsync(txtVersion.Text), txtBulletinResult);

        // ==================== 卡密操作 ====================

        private async void BtnCardInfo_Click(object sender, RoutedEventArgs e)
            => await RunApi("获取卡密信息", () => _client!.GetCardInfoAsync(txtCardNo.Text), txtCardResult);

        private async void BtnCardLogin_Click(object sender, RoutedEventArgs e)
        {
            if (_client == null) { MessageBox.Show("请先初始化"); return; }
            try
            {
                Log(">>> 卡密登录 开始...");
                var result = await _client.CardLoginAsync(txtCardNo.Text, _machineCode, txtVersion.Text, "NetworkAuth-UI-Client");
                LogResult("卡密登录", result);
                txtCardResult.Text = JsonSerializer.Serialize(result, JsonOpts);
                UpdateLoginStatus(
                    GetProp(result, "username"),
                    GetProp(result, "expired_at"),
                    _client.Token ?? ""
                );
                Log($"登录成功! 用户: {GetProp(result, "username")}, 到期: {GetProp(result, "expired_at")}");
            }
            catch (Exception ex)
            {
                LogError("卡密登录", ex);
                txtCardResult.Text = $"错误: {ex.Message}";
            }
        }

        // ==================== 账号管理 ====================

        private async void BtnAccountLogin_Click(object sender, RoutedEventArgs e)
        {
            if (_client == null) { MessageBox.Show("请先初始化"); return; }
            try
            {
                Log(">>> 账号登录 开始...");
                var result = await _client.AccountLoginAsync(txtLoginEmail.Text, txtLoginPassword.Text, _machineCode, txtVersion.Text, "NetworkAuth-UI-Client");
                LogResult("账号登录", result);
                txtAccountResult.Text = JsonSerializer.Serialize(result, JsonOpts);
                UpdateLoginStatus(GetProp(result, "username"), GetProp(result, "expired_at"), _client.Token ?? "");
                Log($"登录成功! 用户: {GetProp(result, "username")}");
            }
            catch (Exception ex)
            {
                LogError("账号登录", ex);
                txtAccountResult.Text = $"错误: {ex.Message}";
            }
        }

        private async void BtnSendCode_Click(object sender, RoutedEventArgs e)
            => await RunApi("发送验证码", () => _client!.SendEmailCodeAsync(txtRegEmail.Text), txtAccountResult);

        private async void BtnRegister_Click(object sender, RoutedEventArgs e)
        {
            if (_client == null) { MessageBox.Show("请先初始化"); return; }
            try
            {
                Log(">>> 账号注册 开始...");
                var result = await _client.RegisterAsync(txtRegEmail.Text, txtRegPassword.Text, txtRegCode.Text, txtRegCard.Text, _machineCode);
                LogResult("账号注册", result);
                txtAccountResult.Text = JsonSerializer.Serialize(result, JsonOpts);
            }
            catch (Exception ex)
            {
                LogError("账号注册", ex);
                txtAccountResult.Text = $"错误: {ex.Message}";
            }
        }

        private async void BtnClaimTrial_Click(object sender, RoutedEventArgs e)
        {
            if (_client == null) { MessageBox.Show("请先初始化"); return; }
            try
            {
                string user = string.IsNullOrEmpty(txtRegEmail.Text) ? txtLoginEmail.Text : txtRegEmail.Text;
                string pass = string.IsNullOrEmpty(txtRegPassword.Text) ? txtLoginPassword.Text : txtRegPassword.Text;
                Log(">>> 领取试用 开始...");
                var result = await _client.ClaimTrialAsync(user, pass);
                LogResult("领取试用", result);
                txtAccountResult.Text = JsonSerializer.Serialize(result, JsonOpts);
            }
            catch (Exception ex)
            {
                LogError("领取试用", ex);
                txtAccountResult.Text = $"错误: {ex.Message}";
            }
        }

        private async void BtnSendResetCode_Click(object sender, RoutedEventArgs e)
            => await RunApi("发送重置码", () => _client!.SendResetCodeAsync(txtResetEmail.Text), txtAccountResult);

        private async void BtnResetPassword_Click(object sender, RoutedEventArgs e)
            => await RunApi("重置密码", () => _client!.ResetPasswordAsync(txtResetEmail.Text, txtResetCode.Text, txtResetNewPassword.Text), txtAccountResult);

        private async void BtnRecharge_Click(object sender, RoutedEventArgs e)
            => await RunApi("卡密充值", () => _client!.RechargeAsync(txtRechargeUser.Text, txtRechargeCard.Text), txtAccountResult);

        private async void BtnChangePassword_Click(object sender, RoutedEventArgs e)
            => await RunApi("修改密码", () => _client!.UpdatePasswordAsync(txtOldPwd.Text, txtNewPwd.Text), txtAccountResult);

        // ==================== 会话状态 ====================

        private async void BtnCheckStatus_Click(object sender, RoutedEventArgs e)
        {
            if (_client == null) { MessageBox.Show("请先初始化"); return; }
            try
            {
                Log(">>> 检测状态（心跳） 开始...");
                var result = await _client.CheckStatusAsync();
                LogResult("检测状态", result);
                txtSessionResult.Text = JsonSerializer.Serialize(result, JsonOpts);
                UpdateLoginStatus(GetProp(result, "username"), GetProp(result, "expired_at"), _client.Token ?? "");
            }
            catch (Exception ex)
            {
                LogError("检测状态", ex);
                txtSessionResult.Text = $"错误: {ex.Message}";
            }
        }

        private async void BtnGetExpired_Click(object sender, RoutedEventArgs e)
            => await RunApi("获取到期时间", () => _client!.GetExpiredAsync(), txtSessionResult);

        private async void BtnLogout_Click(object sender, RoutedEventArgs e)
        {
            if (_client == null) { MessageBox.Show("请先初始化"); return; }
            try
            {
                Log(">>> 退出登录 开始...");
                var result = await _client.LogoutAsync();
                LogResult("退出登录", result);
                txtSessionResult.Text = JsonSerializer.Serialize(result, JsonOpts);
                UpdateLoginStatus("", "", "");
                StopHeartbeat();
                Log("已退出登录");
            }
            catch (Exception ex)
            {
                LogError("退出登录", ex);
                txtSessionResult.Text = $"错误: {ex.Message}";
            }
        }

        private void ChkAutoHeartbeat_Changed(object sender, RoutedEventArgs e)
        {
            if (chkAutoHeartbeat.IsChecked == true)
                StartHeartbeat();
            else
                StopHeartbeat();
        }

        private void StartHeartbeat()
        {
            if (_heartbeatTimer != null) return;
            int interval = int.TryParse(txtHeartbeatInterval.Text, out var v) ? v : 10;
            _heartbeatTimer = new DispatcherTimer
            {
                Interval = TimeSpan.FromSeconds(interval)
            };
            _heartbeatTimer.Tick += async (s, e) =>
            {
                if (_client?.Token != null)
                {
                    try
                    {
                        await _client.CheckStatusAsync();
                        Log("[心跳] OK");
                    }
                    catch (Exception ex)
                    {
                        Log($"[心跳] 失败: {ex.Message}");
                        StopHeartbeat();
                        UpdateLoginStatus("", "", "");
                    }
                }
            };
            _heartbeatTimer.Start();
            Log($"自动心跳已启动，间隔 {interval} 秒");
        }

        private void StopHeartbeat()
        {
            if (_heartbeatTimer != null)
            {
                _heartbeatTimer.Stop();
                _heartbeatTimer = null;
                chkAutoHeartbeat.IsChecked = false;
                Log("自动心跳已停止");
            }
        }

        // ==================== 数据操作 ====================

        private async void BtnGetAppData_Click(object sender, RoutedEventArgs e)
            => await RunApi("获取程序数据", () => _client!.GetAppDataAsync(), txtDataResult);

        private async void BtnGetUserData_Click(object sender, RoutedEventArgs e)
            => await RunApi("获取用户数据", () => _client!.GetUserDataAsync(), txtDataResult);

        private async void BtnSetUserData_Click(object sender, RoutedEventArgs e)
        {
            if (_client == null) { MessageBox.Show("请先初始化"); return; }
            try
            {
                Log(">>> 设置用户数据 开始...");
                var result = await _client.SetUserDataAsync(txtUserData.Text);
                LogResult("设置用户数据", result);
                txtDataResult.Text = JsonSerializer.Serialize(result, JsonOpts);
            }
            catch (Exception ex)
            {
                LogError("设置用户数据", ex);
                txtDataResult.Text = $"错误: {ex.Message}";
            }
        }

        private async void BtnGetVariable_Click(object sender, RoutedEventArgs e)
            => await RunApi("获取变量", () => _client!.GetVariableAsync(txtVarAlias.Text), txtDataResult);

        private void BtnQuickVar_Click(object sender, RoutedEventArgs e)
        {
            if (sender is Button btn && btn.Tag is string alias)
            {
                txtVarAlias.Text = alias;
                BtnGetVariable_Click(sender, e);
            }
        }

        private async void BtnExecuteFunction_Click(object sender, RoutedEventArgs e)
        {
            if (_client == null) { MessageBox.Show("请先初始化"); return; }
            try
            {
                Log($">>> 执行远程函数 [{txtFuncAlias.Text}] 开始...");
                object? paramsObj = null;
                if (!string.IsNullOrWhiteSpace(txtFuncParams.Text))
                {
                    paramsObj = JsonSerializer.Deserialize<JsonElement>(txtFuncParams.Text);
                }
                var result = await _client.ExecuteFunctionAsync(txtFuncAlias.Text, paramsObj);
                LogResult("执行函数", result);
                txtDataResult.Text = JsonSerializer.Serialize(result, JsonOpts);
            }
            catch (Exception ex)
            {
                LogError("执行函数", ex);
                txtDataResult.Text = $"错误: {ex.Message}";
            }
        }

        private void BtnQuickFunc_Click(object sender, RoutedEventArgs e)
        {
            if (sender is Button btn && btn.Tag is string alias)
            {
                txtFuncAlias.Text = alias;
                if (alias == "test_func")
                    txtFuncParams.Text = @"{""x"": 10, ""y"": 20}";
                else if (alias == "greeting")
                    txtFuncParams.Text = @"{""name"": ""NetworkAuth""}";
                BtnExecuteFunction_Click(sender, e);
            }
        }

        // ==================== 风控与转绑 ====================

        private async void BtnBanUser_Click(object sender, RoutedEventArgs e)
            => await RunApi("封停用户", () => _client!.BanUserAsync(txtRiskUser.Text), txtRiskResult);

        private async void BtnBlacklistUser_Click(object sender, RoutedEventArgs e)
            => await RunApi("拉黑用户", () => _client!.AddBlacklistAsync(txtRiskUser.Text), txtRiskResult);

        private async void BtnDeductTime_Click(object sender, RoutedEventArgs e)
        {
            if (_client == null) { MessageBox.Show("请先初始化"); return; }
            int minutes = int.TryParse(txtDeductMinutes.Text, out var v) ? v : 60;
            await RunApi("扣除时间", () => _client!.DeductTimeAsync(txtRiskUser.Text, minutes), txtRiskResult);
        }

        private async void BtnRebindQuery_Click(object sender, RoutedEventArgs e)
        {
            if (_client == null) { MessageBox.Show("请先初始化"); return; }
            try
            {
                Log(">>> 查询绑定设备 开始...");
                var result = await _client.RebindAsync(txtRebindUser.Text, txtRebindPassword.Text);
                LogResult("查询绑定设备", result);
                txtRiskResult.Text = JsonSerializer.Serialize(result, JsonOpts);
            }
            catch (Exception ex)
            {
                LogError("查询绑定设备", ex);
                txtRiskResult.Text = $"错误: {ex.Message}";
            }
        }

        private async void BtnRebind_Click(object sender, RoutedEventArgs e)
        {
            if (_client == null) { MessageBox.Show("请先初始化"); return; }
            try
            {
                Log(">>> 执行转绑 开始...");
                var result = await _client.RebindAsync(
                    txtRebindUser.Text,
                    txtRebindPassword.Text,
                    txtRebindMachine.Text,
                    "",
                    txtRebindDevice.Text
                );
                LogResult("执行转绑", result);
                txtRiskResult.Text = JsonSerializer.Serialize(result, JsonOpts);
            }
            catch (Exception ex)
            {
                LogError("执行转绑", ex);
                txtRiskResult.Text = $"错误: {ex.Message}";
            }
        }

        // ==================== 日志 ====================

        private void BtnClearLog_Click(object sender, RoutedEventArgs e)
        {
            txtLog.Clear();
            Log("日志已清空");
        }
    }
}
