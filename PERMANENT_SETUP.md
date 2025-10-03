# 🔧 Permanent Facebook Bot Setup Guide

## 🎯 **One-Time Setup (Permanent Solution)**

### **Step 1: Get Your Facebook App ID**

1. **Go to Facebook Developers Console**: https://developers.facebook.com/
2. **Create a new app** (or use existing):
   - Click "Create App"
   - Choose "Business" → "Next"
   - Fill in app details:
     - App Name: "Page Automation Bot"
     - App Contact Email: your-email@example.com
     - Business Account: (select or create)
   - Click "Create App"

3. **Get your App ID**:
   - Go to Settings → Basic
   - Copy the **App ID** (it's a number like `123456789012345`)

### **Step 2: Run the Setup Script**

**Option A: Use PowerShell Script (Recommended)**
```powershell
# Run the setup script
.\setup-config.ps1

# Enter your Facebook App ID when prompted
# The script will set all environment variables permanently
```

**Option B: Manual Setup**
```powershell
# Set environment variables manually
[Environment]::SetEnvironmentVariable("FACEBOOK_APP_ID", "YOUR_APP_ID_HERE", "User")
[Environment]::SetEnvironmentVariable("FACEBOOK_APP_SECRET", "5bbf56f81b645d641e94dc0ee62fa35c", "User")
[Environment]::SetEnvironmentVariable("FACEBOOK_ACCESS_TOKEN", "EAAMQ6GorKo8BPiQwFM1ZAuN1jt8kUOPsdDTUAyZAa77pVZB7Gymi3afX4ZCrh6eB7OZCdGrN1O0OmT7qzIhCKDmp0eVmZAhrEsTlDsrqGrDgCZAaZCLm7zReDVIVgilOfZCpdBUaOO0sGZBv3ALbjIXwLOeakp91iMnbKZC60CXzuegD6KabAgjnZAuMKA8B1FJu8OShqlEy3EdQwwZDZD", "User")
[Environment]::SetEnvironmentVariable("FACEBOOK_PAGE_ID", "753876694464870", "User")
[Environment]::SetEnvironmentVariable("FACEBOOK_VERIFY_TOKEN", "my_secure_verify_token_456", "User")
```

### **Step 3: Restart and Test**

1. **Close your current terminal/PowerShell**
2. **Open a new terminal**
3. **Run your bot**:
   ```bash
   go run main.go
   ```
4. **Test the login page**: http://localhost:8080/login
   - Should no longer show "Connecting..."
   - Facebook SDK should initialize properly

## 🎉 **What This Fixes**

- ✅ **"Connecting..." Issue**: Facebook SDK will initialize properly
- ✅ **Invalid App ID Error**: No more Facebook OAuth errors
- ✅ **Permanent Solution**: Environment variables persist across sessions
- ✅ **Professional Login**: Full Facebook OAuth flow works

## 🔍 **Verify It's Working**

1. **Visit**: http://localhost:8080/login
2. **Should see**: "Login with Facebook" button (not "Connecting...")
3. **Click button**: Should open Facebook login popup
4. **Grant permissions**: Should show your pages for selection

## 📱 **Complete Facebook App Setup**

### **Configure Your Facebook App**

1. **Add Messenger Product**:
   - Go to your app → Add Product → Messenger → Set Up

2. **Configure Webhook**:
   - Go to Messenger → Settings
   - Set Callback URL: `https://your-domain.com/webhook`
   - Set Verify Token: `my_secure_verify_token_456`
   - Subscribe to `messages` events

3. **Get Page Access Token**:
   - In Messenger settings, select your page
   - Generate token and copy it
   - Update `FACEBOOK_ACCESS_TOKEN` if needed

## 🚀 **Ready for App Review**

Once you have the real App ID set up:

1. **Test Complete Flow**: Login → Page Selection → Message Automation
2. **Create Screencast**: Follow `SCREENCAST_GUIDE.md`
3. **Submit for Review**: Use `APP_REVIEW_CHECKLIST.md`

## 🆘 **Troubleshooting**

### **Still Getting "Connecting..."?**
- Make sure you restarted your terminal after setting environment variables
- Check if `FACEBOOK_APP_ID` is set: `echo $env:FACEBOOK_APP_ID`
- Verify the App ID is correct (should be a number like `123456789012345`)

### **Facebook Login Not Working?**
- Ensure your Facebook app is properly configured
- Check that the App ID matches your Facebook app
- Verify your app has Messenger product added

### **Need Help?**
- Check `CONFIGURATION_GUIDE.md` for detailed setup
- Review `BOT_TROUBLESHOOTING.md` for common issues
- Use `APP_REVIEW_CHECKLIST.md` for submission preparation

---

**💡 Pro Tip**: This setup is permanent! Once you run the script and restart your terminal, the Facebook login will work perfectly every time you start your bot.
