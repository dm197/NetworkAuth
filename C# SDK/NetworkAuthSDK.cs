using System;
using System.Collections.Generic;
using System.Net.Http;
using System.Security.Cryptography;
using System.Text;
using System.Text.Json;
using System.Threading.Tasks;
using Org.BouncyCastle.Crypto.Parameters;
using BcChaCha20Poly1305 = Org.BouncyCastle.Crypto.Modes.ChaCha20Poly1305;

namespace NetworkAuthSDK
{
    /// <summary>
    /// 加解密编解码器，支持 AES-256-GCM 和 ChaCha20-Poly1305
    /// </summary>
    public class CryptoCodec
    {
        public const int ALGORITHM_NONE = 0;
        public const int ALGORITHM_AES_GCM = 1;
        public const int ALGORITHM_CHACHA20 = 2;

        private readonly int _algorithm;
        private readonly byte[]? _aesKey;
        private readonly byte[]? _chacha20Key;

        public CryptoCodec(int algorithm, string aesKey = "", string chacha20Key = "")
        {
            _algorithm = algorithm;
            if (!string.IsNullOrEmpty(aesKey))
            {
                _aesKey = HexToBytes(aesKey);
                if (_aesKey.Length != 32)
                    throw new ArgumentException($"AES-256-GCM 密钥必须为 32 字节（64 位十六进制），当前 {_aesKey.Length} 字节");
            }
            if (!string.IsNullOrEmpty(chacha20Key))
            {
                _chacha20Key = HexToBytes(chacha20Key);
                if (_chacha20Key.Length != 32)
                    throw new ArgumentException($"ChaCha20-Poly1305 密钥必须为 32 字节（64 位十六进制），当前 {_chacha20Key.Length} 字节");
            }
        }

        private byte[] GetKey()
        {
            switch (_algorithm)
            {
                case ALGORITHM_AES_GCM:
                    if (_aesKey == null) throw new ArgumentException("AES-256-GCM 密钥为空");
                    return _aesKey;
                case ALGORITHM_CHACHA20:
                    if (_chacha20Key == null) throw new ArgumentException("ChaCha20-Poly1305 密钥为空");
                    return _chacha20Key;
                default:
                    throw new ArgumentException($"不支持的算法: {_algorithm}");
            }
        }

        public string Encrypt(string plaintext)
        {
            if (_algorithm == ALGORITHM_NONE)
                return plaintext;

            byte[] key = GetKey();
            byte[] nonce = new byte[12];
            using (var rng = RandomNumberGenerator.Create())
            {
                rng.GetBytes(nonce);
            }

            byte[] plainBytes = Encoding.UTF8.GetBytes(plaintext);
            byte[] ciphertext;

            if (_algorithm == ALGORITHM_AES_GCM)
            {
                using (var gcm = new AesGcm(key, 16))
                {
                    ciphertext = new byte[plainBytes.Length];
                    byte[] tag = new byte[16];
                    gcm.Encrypt(nonce, plainBytes, ciphertext, tag);
                    // 输出格式: base64(nonce + ciphertext + tag)
                    byte[] result = new byte[nonce.Length + ciphertext.Length + tag.Length];
                    Buffer.BlockCopy(nonce, 0, result, 0, nonce.Length);
                    Buffer.BlockCopy(ciphertext, 0, result, nonce.Length, ciphertext.Length);
                    Buffer.BlockCopy(tag, 0, result, nonce.Length + ciphertext.Length, tag.Length);
                    return Convert.ToBase64String(result);
                }
            }
            else if (_algorithm == ALGORITHM_CHACHA20)
            {
                // 使用 BouncyCastle 纯托管实现，跨平台兼容（Windows 原生不支持 ChaCha20Poly1305）
                var cipher = new BcChaCha20Poly1305();
                var keyParam = new KeyParameter(key);
                var parameters = new AeadParameters(keyParam, 128, nonce);
                cipher.Init(true, parameters);

                byte[] output = new byte[cipher.GetOutputSize(plainBytes.Length)];
                int len = cipher.ProcessBytes(plainBytes, 0, plainBytes.Length, output, 0);
                len += cipher.DoFinal(output, len);

                // BouncyCastle 输出: ciphertext + tag(16)，组装为 nonce + ciphertext + tag
                byte[] result = new byte[nonce.Length + len];
                Buffer.BlockCopy(nonce, 0, result, 0, nonce.Length);
                Buffer.BlockCopy(output, 0, result, nonce.Length, len);
                return Convert.ToBase64String(result);
            }

            throw new ArgumentException($"不支持的算法: {_algorithm}");
        }

        public string Decrypt(string ciphertext)
        {
            if (_algorithm == ALGORITHM_NONE)
                return ciphertext;

            byte[] key = GetKey();
            byte[] raw = Convert.FromBase64String(ciphertext);
            byte[] nonce = new byte[12];
            byte[] tag = new byte[16];
            byte[] ct = new byte[raw.Length - nonce.Length - tag.Length];

            Buffer.BlockCopy(raw, 0, nonce, 0, nonce.Length);
            Buffer.BlockCopy(raw, nonce.Length, ct, 0, ct.Length);
            Buffer.BlockCopy(raw, nonce.Length + ct.Length, tag, 0, tag.Length);

            byte[] plainBytes;

            if (_algorithm == ALGORITHM_AES_GCM)
            {
                using (var gcm = new AesGcm(key, 16))
                {
                    plainBytes = new byte[ct.Length];
                    gcm.Decrypt(nonce, ct, tag, plainBytes);
                }
            }
            else if (_algorithm == ALGORITHM_CHACHA20)
            {
                // 使用 BouncyCastle 纯托管实现，跨平台兼容
                // raw 格式: nonce(12) + ciphertext + tag(16)，BouncyCastle 需要 ciphertext + tag 连续传入
                byte[] ctWithTag = new byte[raw.Length - nonce.Length];
                Buffer.BlockCopy(raw, nonce.Length, ctWithTag, 0, ctWithTag.Length);

                var cipher = new BcChaCha20Poly1305();
                var keyParam = new KeyParameter(key);
                var parameters = new AeadParameters(keyParam, 128, nonce);
                cipher.Init(false, parameters);

                plainBytes = new byte[cipher.GetOutputSize(ctWithTag.Length)];
                int len = cipher.ProcessBytes(ctWithTag, 0, ctWithTag.Length, plainBytes, 0);
                len += cipher.DoFinal(plainBytes, len);
                // plainBytes[0..len] 即为明文，但数组可能有多余空间，截取实际长度
                if (len < plainBytes.Length)
                {
                    byte[] trimmed = new byte[len];
                    Buffer.BlockCopy(plainBytes, 0, trimmed, 0, len);
                    plainBytes = trimmed;
                }
            }
            else
            {
                throw new ArgumentException($"不支持的算法: {_algorithm}");
            }

            return Encoding.UTF8.GetString(plainBytes);
        }

        private static byte[] HexToBytes(string hex)
        {
            hex = hex.Trim().ToLowerInvariant();
            if (hex.Length % 2 != 0)
                throw new ArgumentException($"十六进制密钥长度必须为偶数，当前 {hex.Length} 个字符");
            byte[] bytes = new byte[hex.Length / 2];
            for (int i = 0; i < bytes.Length; i++)
            {
                bytes[i] = Convert.ToByte(hex.Substring(i * 2, 2), 16);
            }
            return bytes;
        }
    }

    /// <summary>
    /// NetworkAuth 客户端 SDK
    /// </summary>
    public class NetworkAuthClient
    {
        // API 类型常量（1-25 连续编号）
        public const int API_GET_BULLETIN = 1;
        public const int API_GET_UPDATE = 2;
        public const int API_CHECK_VERSION = 3;
        public const int API_GET_CARD_INFO = 4;
        public const int API_CARD_LOGIN = 5;
        public const int API_ACCOUNT_LOGIN = 6;
        public const int API_ACCOUNT_REGISTER = 7;
        public const int API_RECHARGE = 8;
        public const int API_SEND_EMAIL_CODE = 9;
        public const int API_CLAIM_TRIAL = 10;
        public const int API_SEND_RESET_CODE = 11;
        public const int API_RESET_PASSWORD = 12;
        public const int API_LOGOUT = 13;
        public const int API_GET_EXPIRED = 14;
        public const int API_CHECK_STATUS = 15;
        public const int API_GET_APP_DATA = 16;
        public const int API_GET_VARIABLE = 17;
        public const int API_EXECUTE_FUNCTION = 18;
        public const int API_GET_USER_DATA = 19;
        public const int API_UPDATE_PASSWORD = 20;
        public const int API_REBIND = 21;
        public const int API_SET_USER_DATA = 22;
        public const int API_BAN_USER = 23;
        public const int API_ADD_BLACKLIST = 24;
        public const int API_DEDUCT_TIME = 25;

        private readonly string _serverUrl;
        private readonly string _appUuid;
        private readonly string _appSecret;
        private readonly int _algorithm;
        private readonly CryptoCodec _codec;
        private readonly HttpClient _httpClient;

        public string? Token { get; set; }

        public NetworkAuthClient(string serverUrl, string appUuid, string appSecret,
                                  string aesKey = "", string chacha20Key = "", int algorithm = 1)
        {
            _serverUrl = serverUrl.TrimEnd('/');
            _appUuid = appUuid;
            _appSecret = appSecret;
            _algorithm = algorithm;
            _codec = new CryptoCodec(algorithm, aesKey, chacha20Key);
            _httpClient = new HttpClient { Timeout = TimeSpan.FromSeconds(30) };
        }

        private string Sign(string appUuid, int apiType, int algorithm, string data,
                            long timestamp, string secret)
        {
            string raw = $"{appUuid}|{apiType}|{algorithm}|{data}|{timestamp}|{secret}";
            using (var sha256 = SHA256.Create())
            {
                byte[] hash = sha256.ComputeHash(Encoding.UTF8.GetBytes(raw));
                return BitConverter.ToString(hash).Replace("-", "").ToUpperInvariant();
            }
        }

        public async Task<JsonElement> CallAsync(int apiType, object payload)
        {
            string plaintext = JsonSerializer.Serialize(payload);
            string encryptedData = _codec.Encrypt(plaintext);
            long timestamp = DateTimeOffset.UtcNow.ToUnixTimeSeconds();
            string sign = Sign(_appUuid, apiType, _algorithm, encryptedData, timestamp, _appSecret);

            var body = new
            {
                app_uuid = _appUuid,
                api_type = apiType,
                algorithm = _algorithm,
                data = encryptedData,
                timestamp = timestamp,
                sign = sign
            };

            string jsonBody = JsonSerializer.Serialize(body);
            var content = new StringContent(jsonBody, Encoding.UTF8, "application/json");
            var response = await _httpClient.PostAsync($"{_serverUrl}/api/open", content);
            string responseJson = await response.Content.ReadAsStringAsync();

            using (var doc = JsonDocument.Parse(responseJson))
            {
                var root = doc.RootElement;
                if (root.GetProperty("code").GetInt32() != 0)
                {
                    throw new Exception($"API错误: {root.GetProperty("msg").GetString()}");
                }

                if (root.TryGetProperty("data", out var dataEl) &&
                    dataEl.ValueKind == JsonValueKind.String)
                {
                    string? encryptedResult = dataEl.GetString();
                    if (string.IsNullOrEmpty(encryptedResult))
                        return default;

                    string decrypted = _codec.Decrypt(encryptedResult);
                    return JsonDocument.Parse(decrypted).RootElement.Clone();
                }
            }

            return default;
        }

        // ==================== 基础信息 ====================

        public async Task<JsonElement> GetBulletinAsync()
            => await CallAsync(API_GET_BULLETIN, new { });

        public async Task<JsonElement> GetUpdateInfoAsync()
            => await CallAsync(API_GET_UPDATE, new { });

        public async Task<JsonElement> CheckVersionAsync(string version)
            => await CallAsync(API_CHECK_VERSION, new { version });

        public async Task<JsonElement> GetCardInfoAsync(string card)
            => await CallAsync(API_GET_CARD_INFO, new { card });

        // ==================== 登录/注册 ====================

        public async Task<JsonElement> CardLoginAsync(string card, string machineCode = "",
            string version = "1.0.0", string deviceName = "")
        {
            var result = await CallAsync(API_CARD_LOGIN, new
            {
                card,
                machine_code = machineCode,
                version,
                device_name = deviceName
            });

            if (result.ValueKind == JsonValueKind.Object &&
                result.TryGetProperty("token", out var tokenEl))
            {
                Token = tokenEl.GetString();
            }
            return result;
        }

        public async Task<JsonElement> AccountLoginAsync(string username, string password,
            string machineCode = "", string version = "1.0.0", string deviceName = "")
        {
            var result = await CallAsync(API_ACCOUNT_LOGIN, new
            {
                username,
                password,
                machine_code = machineCode,
                version,
                device_name = deviceName
            });

            if (result.ValueKind == JsonValueKind.Object &&
                result.TryGetProperty("token", out var tokenEl))
            {
                Token = tokenEl.GetString();
            }
            return result;
        }

        // ==================== 会话操作 ====================

        public async Task<JsonElement> LogoutAsync()
        {
            var result = await CallAsync(API_LOGOUT, new { token = Token });
            Token = null;
            return result;
        }

        public async Task<JsonElement> CheckStatusAsync()
            => await CallAsync(API_CHECK_STATUS, new { token = Token });

        public async Task<JsonElement> GetExpiredAsync()
            => await CallAsync(API_GET_EXPIRED, new { token = Token });

        // ==================== 数据操作 ====================

        public async Task<JsonElement> GetAppDataAsync()
            => await CallAsync(API_GET_APP_DATA, new { token = Token });

        public async Task<JsonElement> GetVariableAsync(string alias)
            => await CallAsync(API_GET_VARIABLE, new { token = Token, alias });

        public async Task<JsonElement> ExecuteFunctionAsync(string alias, object? parameters = null)
            => await CallAsync(API_EXECUTE_FUNCTION, new { token = Token, alias, @params = parameters ?? new { } });

        public async Task<JsonElement> GetUserDataAsync()
            => await CallAsync(API_GET_USER_DATA, new { token = Token });

        public async Task<JsonElement> SetUserDataAsync(string data)
            => await CallAsync(API_SET_USER_DATA, new { token = Token, data });

        // ==================== 账号操作 ====================

        public async Task<JsonElement> UpdatePasswordAsync(string oldPassword, string newPassword)
            => await CallAsync(API_UPDATE_PASSWORD, new { token = Token, old_password = oldPassword, new_password = newPassword });

        public async Task<JsonElement> RechargeAsync(string username, string card)
            => await CallAsync(API_RECHARGE, new { username, card });

        // ==================== 注册 / 找回密码 ====================

        public async Task<JsonElement> RegisterAsync(string email, string password,
            string code = "", string card = "", string machineCode = "")
            => await CallAsync(API_ACCOUNT_REGISTER, new
            {
                email,
                password,
                code,
                card,
                machine_code = machineCode
            });

        public async Task<JsonElement> SendEmailCodeAsync(string email)
            => await CallAsync(API_SEND_EMAIL_CODE, new { email });

        public async Task<JsonElement> ClaimTrialAsync(string username, string password)
            => await CallAsync(API_CLAIM_TRIAL, new { username, password });

        public async Task<JsonElement> SendResetCodeAsync(string email)
            => await CallAsync(API_SEND_RESET_CODE, new { email });

        public async Task<JsonElement> ResetPasswordAsync(string email, string code, string newPassword)
            => await CallAsync(API_RESET_PASSWORD, new { email, code, new_password = newPassword });

        // ==================== 转绑 ====================

        public async Task<JsonElement> RebindAsync(string username, string password,
            string machineCode = "", string replaceMachine = "", string deviceName = "")
            => await CallAsync(API_REBIND, new
            {
                username,
                password,
                machine_code = machineCode,
                replace_machine = replaceMachine,
                device_name = deviceName
            });

        // ==================== 风控操作 ====================

        public async Task<JsonElement> BanUserAsync(string username)
            => await CallAsync(API_BAN_USER, new { username });

        public async Task<JsonElement> AddBlacklistAsync(string username)
            => await CallAsync(API_ADD_BLACKLIST, new { username });

        public async Task<JsonElement> DeductTimeAsync(string username, int minutes)
            => await CallAsync(API_DEDUCT_TIME, new { username, minutes });
    }
}
