# Facebook Bot Configuration Guide

## Environment Variables Setup

Create a `.env` file in your project root with the following variables:

```bash
# Facebook App Configuration
FACEBOOK_APP_ID=your_app_id_here
FACEBOOK_APP_SECRET=your_app_secret_here
FACEBOOK_ACCESS_TOKEN=your_page_access_token_here
FACEBOOK_PAGE_ID=your_page_id_here
FACEBOOK_VERIFY_TOKEN=my_secure_verify_token_456

# Server Configuration
PORT=8080
HOST=localhost
```

## How to Get Each Credential

### 1. FACEBOOK_APP_ID
1. Go to [Facebook Developers Console](https://developers.facebook.com/)
2. Create a new app or select existing app
3. Go to Settings → Basic
4. Copy the "App ID"

### 2. FACEBOOK_APP_SECRET
1. In the same Basic settings page
2. Click "Show" next to App Secret
3. Copy the "App Secret"

### 3. FACEBOOK_ACCESS_TOKEN
1. In your app, go to Messenger → Settings
2. Under "Access Tokens", select your page
3. Click "Generate Token" or copy existing token
4. This is your Page Access Token

### 4. FACEBOOK_PAGE_ID
1. Go to your Facebook page
2. Click "About" in the left sidebar
3. Scroll down to find "Page ID" (numeric value)

### 5. FACEBOOK_VERIFY_TOKEN
- This is a custom string you create
- Can be any secure string (e.g., "my_secure_verify_token_456")
- Used to verify webhook setup with Facebook

## Running the Application

### Development Mode
```bash
# Set environment variables
export FACEBOOK_APP_ID="your_app_id"
export FACEBOOK_APP_SECRET="your_app_secret"
export FACEBOOK_ACCESS_TOKEN="your_access_token"
export FACEBOOK_PAGE_ID="your_page_id"
export FACEBOOK_VERIFY_TOKEN="your_verify_token"

# Run the application
go run main.go
```

### Production Mode
```bash
# Load from .env file (you'll need to implement this)
go run main.go
```

## Webhook Configuration

### 1. Set Webhook URL
- Go to your app → Messenger → Settings
- Set webhook URL: `https://your-domain.com/webhook`
- Set verify token: `my_secure_verify_token_456`

### 2. Subscribe to Events
- Subscribe to `messages` events
- This allows your bot to receive message notifications

### 3. Test Webhook
- Use the test button in Facebook Console
- Or visit: `https://your-domain.com/webhook?hub.mode=subscribe&hub.verify_token=my_secure_verify_token_456&hub.challenge=test123`

## Security Best Practices

### 1. Never Commit Credentials
- Add `.env` to `.gitignore`
- Use environment variables in production
- Rotate tokens regularly

### 2. Validate Webhook Requests
- Always verify the webhook signature
- Check the verify token
- Validate request format

### 3. Rate Limiting
- Implement rate limiting for API calls
- Handle Facebook API errors gracefully
- Monitor usage and costs

## Testing Your Setup

### 1. Test Webhook Verification
```bash
curl "https://your-domain.com/webhook?hub.mode=subscribe&hub.verify_token=my_secure_verify_token_456&hub.challenge=test123"
```

### 2. Test Message Sending
- Send a message to your Facebook page
- Check if your bot responds
- Monitor logs for errors

### 3. Test Facebook Login
- Visit `https://your-domain.com/login`
- Test the login flow
- Verify page selection works

## Troubleshooting

### Common Issues

#### Webhook Not Responding
- Check if your server is running
- Verify webhook URL is correct
- Check firewall settings
- Ensure HTTPS is enabled

#### Access Token Invalid
- Verify token is for the correct page
- Check if token has expired
- Ensure token has required permissions

#### App Secret Mismatch
- Double-check App Secret value
- Ensure no extra spaces or characters
- Verify it's from the correct app

### Debug Mode
Enable debug logging by setting:
```bash
export LOG_LEVEL=debug
```

## Production Deployment

### 1. Environment Setup
- Set all required environment variables
- Use secure secret management
- Enable HTTPS
- Set up monitoring

### 2. Database (Optional)
- Add database for message persistence
- Store user preferences
- Track message history

### 3. Monitoring
- Set up error tracking
- Monitor API usage
- Track response times
- Set up alerts

## App Review Preparation

### 1. Test Everything
- Complete user flows
- Error handling
- Permission requests
- Message automation

### 2. Create Screencast
- Follow the screencast guide
- Show all features
- Demonstrate value
- Keep it professional

### 3. Prepare Documentation
- App description
- Use case explanation
- Permission justification
- Privacy policy

## Support and Resources

### Facebook Resources
- [Facebook Developers Documentation](https://developers.facebook.com/docs/)
- [Messenger Platform Documentation](https://developers.facebook.com/docs/messenger-platform/)
- [App Review Guidelines](https://developers.facebook.com/docs/app-review/)

### Community Support
- [Facebook Developers Community](https://developers.facebook.com/community/)
- [Stack Overflow](https://stackoverflow.com/questions/tagged/facebook-messenger)
- [GitHub Issues](https://github.com/your-repo/issues)

Remember: Always test your configuration thoroughly before submitting for App Review!
