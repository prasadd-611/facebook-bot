# Facebook Bot Configuration Setup Script
# Run this script to set up your environment variables permanently

Write-Host "🔧 Facebook Bot Configuration Setup" -ForegroundColor Green
Write-Host "=================================" -ForegroundColor Green

# Get Facebook App ID from user
$appId = Read-Host "Enter your Facebook App ID (from Facebook Developers Console)"
if ([string]::IsNullOrWhiteSpace($appId)) {
    Write-Host "❌ App ID cannot be empty!" -ForegroundColor Red
    exit 1
}

# Set environment variables permanently
Write-Host "Setting environment variables..." -ForegroundColor Yellow

[Environment]::SetEnvironmentVariable("FACEBOOK_APP_ID", $appId, "User")
[Environment]::SetEnvironmentVariable("FACEBOOK_APP_SECRET", "5bbf56f81b645d641e94dc0ee62fa35c", "User")
[Environment]::SetEnvironmentVariable("FACEBOOK_ACCESS_TOKEN", "EAAMQ6GorKo8BPiQwFM1ZAuN1jt8kUOPsdDTUAyZAa77pVZB7Gymi3afX4ZCrh6eB7OZCdGrN1O0OmT7qzIhCKDmp0eVmZAhrEsTlDsrqGrDgCZAaZCLm7zReDVIVgilOfZCpdBUaOO0sGZBv3ALbjIXwLOeakp91iMnbKZC60CXzuegD6KabAgjnZAuMKA8B1FJu8OShqlEy3EdQwwZDZD", "User")
[Environment]::SetEnvironmentVariable("FACEBOOK_PAGE_ID", "753876694464870", "User")
[Environment]::SetEnvironmentVariable("FACEBOOK_VERIFY_TOKEN", "my_secure_verify_token_456", "User")

Write-Host "✅ Environment variables set successfully!" -ForegroundColor Green
Write-Host ""
Write-Host "📋 Configuration Summary:" -ForegroundColor Cyan
Write-Host "  App ID: $appId" -ForegroundColor White
Write-Host "  Page ID: 753876694464870" -ForegroundColor White
Write-Host "  Verify Token: my_secure_verify_token_456" -ForegroundColor White
Write-Host ""
Write-Host "🚀 Next Steps:" -ForegroundColor Yellow
Write-Host "  1. Restart your terminal/PowerShell" -ForegroundColor White
Write-Host "  2. Run: go run main.go" -ForegroundColor White
Write-Host "  3. Visit: http://localhost:8080/login" -ForegroundColor White
Write-Host ""
Write-Host "💡 The Facebook login page should now work without 'Connecting...' issues!" -ForegroundColor Green
