# Facebook Page Automation Bot

A powerful Go-based Facebook Messenger bot that helps businesses automate customer conversations on their Facebook pages.

## 🚀 Features

- **Automated Messaging**: Respond to customer messages automatically
- **Facebook Login Integration**: Secure OAuth authentication
- **Page Selection**: Choose which pages to automate
- **Customizable Responses**: Configure different responses for different scenarios
- **Webhook Support**: Real-time message processing
- **Admin Dashboard**: Monitor bot activity and performance
- **App Review Ready**: Prepared for Facebook App Review submission

## 📋 Prerequisites

- Go 1.19 or higher
- Facebook Developer Account
- Facebook Page (for testing)
- Webhook URL (ngrok, Heroku, or similar)

## 🛠️ Installation

### 1. Clone the Repository
```bash
git clone <your-repo-url>
cd facebook-bot
```

### 2. Install Dependencies
```bash
go mod tidy
```

### 3. Configure Environment Variables
Create a `.env` file with your Facebook app credentials:

```bash
FACEBOOK_APP_ID=your_app_id_here
FACEBOOK_APP_SECRET=your_app_secret_here
FACEBOOK_ACCESS_TOKEN=your_page_access_token_here
FACEBOOK_PAGE_ID=your_page_id_here
FACEBOOK_VERIFY_TOKEN=my_secure_verify_token_456
```

### 4. Run the Application
```bash
go run main.go
```

## 🔧 Configuration

### Facebook App Setup

1. **Create Facebook App**
   - Go to [Facebook Developers Console](https://developers.facebook.com/)
   - Create a new app
   - Add Messenger product

2. **Configure Webhook**
   - Set webhook URL: `https://your-domain.com/webhook`
   - Set verify token: `my_secure_verify_token_456`
   - Subscribe to `messages` events

3. **Get Required Permissions**
   - `pages_messaging` - Send/receive messages
   - `pages_read_engagement` - Read page interactions
   - `pages_manage_metadata` - Manage page metadata
   - `pages_show_list` - List user's pages

### Webhook Setup

For local development, use ngrok:
```bash
# Install ngrok
# Download from https://ngrok.com/download

# Start your bot
go run main.go

# In another terminal, expose port 8080
ngrok http 8080
```

## 📱 Usage

### 1. Access the Bot
- Visit `http://localhost:8080` for the status page
- Visit `http://localhost:8080/login` for Facebook login

### 2. Login with Facebook
- Click "Login with Facebook"
- Grant required permissions
- Select the page you want to automate

### 3. Test Messaging
- Send a message to your Facebook page
- The bot will automatically respond
- Check the logs for message processing

## 🎥 App Review Submission

This bot is prepared for Facebook App Review submission. Follow these steps:

### 1. Complete Setup
- [ ] Configure all environment variables
- [ ] Test all functionality
- [ ] Ensure webhook is working
- [ ] Verify message automation

### 2. Create Screencast
- Follow the [Screencast Guide](SCREENCAST_GUIDE.md)
- Record 2-5 minute demonstration
- Show all key features
- Explain permission usage

### 3. Submit for Review
- Go to Facebook App Review dashboard
- Request `pages_messaging` permission
- Upload screencast video
- Provide detailed descriptions

### 4. Required Documentation
- [ ] App description and use case
- [ ] Privacy policy
- [ ] Terms of service
- [ ] Screencast video
- [ ] Permission justification

## 📁 Project Structure

```
facebook-bot/
├── config/
│   └── config.go          # Configuration management
├── static/
│   └── facebook-login.html # Facebook login page
├── main.go                # Main application
├── go.mod                 # Go dependencies
├── go.sum                 # Go dependencies checksum
├── README.md              # This file
├── CONFIGURATION_GUIDE.md # Detailed setup guide
├── SCREENCAST_GUIDE.md    # App Review screencast guide
└── APP_REVIEW_CHECKLIST.md # Submission checklist
```

## 🔒 Security

- Environment variables for sensitive data
- Webhook signature verification
- Input validation and sanitization
- Rate limiting for API calls
- Secure token handling

## 🚨 Troubleshooting

### Common Issues

#### Webhook Not Responding
- Check if server is running
- Verify webhook URL is correct
- Ensure HTTPS is enabled
- Check firewall settings

#### Access Token Invalid
- Verify token is for correct page
- Check if token has expired
- Ensure token has required permissions

#### Facebook Login Not Working
- Check App ID is correct
- Verify app is properly configured
- Check browser console for errors

### Debug Mode
Enable debug logging:
```bash
export LOG_LEVEL=debug
go run main.go
```

## 📊 Monitoring

The bot includes built-in monitoring:
- Message processing logs
- Error tracking
- Performance metrics
- Webhook status

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🆘 Support

- Check the [Configuration Guide](CONFIGURATION_GUIDE.md)
- Review the [App Review Checklist](APP_REVIEW_CHECKLIST.md)
- Follow the [Screencast Guide](SCREENCAST_GUIDE.md)
- Open an issue for bugs or questions

## 🔄 Updates

### Version 1.0.0
- Initial release
- Basic message automation
- Facebook login integration
- Webhook support
- App Review preparation

## 📞 Contact

For questions or support, please open an issue or contact the maintainers.

---

**Note**: This bot is designed for legitimate business use cases. Ensure compliance with Facebook's policies and local regulations when using automated messaging.
