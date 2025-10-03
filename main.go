package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"facebook-bot/config"

	"github.com/gin-gonic/gin"
)

type FacebookWebhook struct {
    config        config.FacebookConfig
    messageCount  int
    lastActivity  string
}

type WebhookRequest struct {
    Object string `json:"object"`
    Entry  []struct {
        Messaging []struct {
            Sender struct {
                ID string `json:"id"`
            } `json:"sender"`
            Message struct {
                Text string `json:"text"`
            } `json:"message"`
        } `json:"messaging"`
    } `json:"entry"`
}

type SendMessageRequest struct {
    Recipient struct {
        ID string `json:"id"`
    } `json:"recipient"`
    Message struct {
        Text string `json:"text"`
    } `json:"message"`
}

func main() {
    fbWebhook := &FacebookWebhook{
        config: config.GetFacebookConfig(),
    }

    router := gin.Default()
    
    // Load HTML templates
    router.LoadHTMLGlob("static/*.html")

    // Serve static files and favicon
    router.Static("/static", "./static")
    router.GET("/favicon.ico", func(c *gin.Context) {
        c.File("./static/favicon.ico")
    })
    
    // Facebook Login page
    router.GET("/login", func(c *gin.Context) {
        c.HTML(200, "facebook-login.html", gin.H{
            "AppID": fbWebhook.config.AppID,
        })
    })
    
    // Demo page
    router.GET("/demo", func(c *gin.Context) {
        c.File("./static/demo.html")
    })
    
        // Test login page (no Facebook SDK required)
        router.GET("/test-login", func(c *gin.Context) {
            c.File("./static/test-login.html")
        })

        // Privacy Policy page
        router.GET("/privacy", func(c *gin.Context) {
            c.File("./static/privacy.html")
        })

        // Terms of Service page
        router.GET("/terms", func(c *gin.Context) {
            c.File("./static/terms.html")
        })

        // About/App Information page
        router.GET("/about", func(c *gin.Context) {
            c.File("./static/about.html")
        })

    // Root endpoint - show bot status page
    router.GET("/", fbWebhook.showStatusPage)
    
    // Webhook verification endpoint
    router.GET("/webhook", fbWebhook.verifyWebhook)
    
    // Webhook message handling endpoint
    router.POST("/webhook", fbWebhook.handleWebhook)
    
    // Health check endpoint
    router.GET("/health", func(c *gin.Context) {
        c.JSON(200, gin.H{"status": "ok"})
    })

    // Bot status API endpoint
    router.GET("/api/status", fbWebhook.getBotStatus)
    
    // Test webhook endpoint for debugging
    router.POST("/test-webhook", fbWebhook.testWebhook)
    
    // API endpoint to handle page selection
    router.POST("/api/select-page", fbWebhook.selectPage)

    port := "8080"
    log.Printf("Facebook Messenger bot server starting on port %s", port)
    log.Fatal(router.Run(":" + port))
}

// Verify webhook for Facebook
func (fb *FacebookWebhook) verifyWebhook(c *gin.Context) {
    mode := c.Query("hub.mode")
    token := c.Query("hub.verify_token")
    challenge := c.Query("hub.challenge")

    // Log all verification attempts for debugging
    log.Printf("Webhook verification attempt - Mode: '%s', Token: '%s', Challenge: '%s'", mode, token, challenge)

    // Handle Facebook's periodic re-verification attempts
    if mode == "subscribe" && token == fb.config.VerifyToken {
        log.Println("Webhook verified successfully")
        c.String(200, challenge)
        return
    }

    // Handle empty parameters (Facebook sometimes sends these)
    if mode == "" && token == "" {
        log.Println("Facebook sent empty verification parameters - this is normal, returning 200")
        c.String(200, "OK")
        return
    }

    log.Printf("Webhook verification failed. Mode: '%s', Token: '%s'", mode, token)
    c.String(403, "Verification failed")
}

// Handle incoming webhook messages
func (fb *FacebookWebhook) handleWebhook(c *gin.Context) {
    var webhookReq WebhookRequest

    if err := c.BindJSON(&webhookReq); err != nil {
        log.Printf("Error parsing webhook request: %v", err)
        c.JSON(400, gin.H{"error": "Invalid JSON"})
        return
    }

    if webhookReq.Object != "page" {
        log.Printf("Invalid object type: %s", webhookReq.Object)
        c.JSON(400, gin.H{"error": "Invalid object type"})
        return
    }

    // Process each entry
    for _, entry := range webhookReq.Entry {
        for _, messaging := range entry.Messaging {
            senderID := messaging.Sender.ID
            messageText := messaging.Message.Text

            if messageText != "" {
                log.Printf("Received message from %s: %s", senderID, messageText)
                
                // Update statistics
                fb.messageCount++
                fb.lastActivity = fmt.Sprintf("Message from %s: %s", senderID, messageText)
                
                // Auto-reply to the message
                go fb.sendAutoReply(senderID, messageText)
            }
        }
    }

    c.JSON(200, gin.H{"status": "ok"})
}

// Send automatic reply
func (fb *FacebookWebhook) sendAutoReply(recipientID, receivedMessage string) {
    // Customize your auto-reply logic here
    replyMessage := fb.generateReply(receivedMessage)

    messageReq := SendMessageRequest{}
    messageReq.Recipient.ID = recipientID
    messageReq.Message.Text = replyMessage

    err := fb.sendFacebookMessage(messageReq)
    if err != nil {
        log.Printf("Error sending message: %v", err)
    } else {
        log.Printf("Auto-reply sent to %s: %s", recipientID, replyMessage)
    }
}

// Generate reply based on received message
func (fb *FacebookWebhook) generateReply(receivedMessage string) string {
    receivedMessage = strings.ToLower(strings.TrimSpace(receivedMessage))

    // Customize your reply logic here
    switch {
    case strings.Contains(receivedMessage, "hello") || strings.Contains(receivedMessage, "hi"):
        return "Hello! Thanks for messaging us. How can I help you today?"
    case strings.Contains(receivedMessage, "help"):
        return "I'm here to help! Please let me know what you need assistance with."
    case strings.Contains(receivedMessage, "thank"):
        return "You're welcome! Is there anything else I can help you with?"
    case strings.Contains(receivedMessage, "bye"):
        return "Goodbye! Have a great day!"
    default:
        return "Thanks for your message! Our team will get back to you soon if you need further assistance."
    }
}

// Send message via Facebook Graph API
func (fb *FacebookWebhook) sendFacebookMessage(messageReq SendMessageRequest) error {
    url := fmt.Sprintf("https://graph.facebook.com/v18.0/me/messages?access_token=%s", fb.config.AccessToken)

    jsonData, err := json.Marshal(messageReq)
    if err != nil {
        return fmt.Errorf("error marshaling message: %v", err)
    }

    // Debug: Log the request being sent
    log.Printf("Sending message to Facebook API: %s", string(jsonData))

    resp, err := http.Post(url, "application/json", strings.NewReader(string(jsonData)))
    if err != nil {
        return fmt.Errorf("error sending request: %v", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        body, _ := io.ReadAll(resp.Body)
        log.Printf("Facebook API error response: %s - %s", resp.Status, string(body))
        return fmt.Errorf("facebook API error: %s - %s", resp.Status, string(body))
    }

    log.Printf("Message sent successfully to recipient: %s", messageReq.Recipient.ID)
    return nil
}

// Show status page with bot information
func (fb *FacebookWebhook) showStatusPage(c *gin.Context) {
    html := `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Facebook Bot Status</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; background: #f5f5f5; }
        .container { max-width: 800px; margin: 0 auto; background: white; padding: 30px; border-radius: 10px; box-shadow: 0 2px 10px rgba(0,0,0,0.1); }
        .header { text-align: center; margin-bottom: 30px; }
        .status { padding: 15px; border-radius: 5px; margin: 10px 0; }
        .status.online { background: #d4edda; color: #155724; border: 1px solid #c3e6cb; }
        .status.offline { background: #f8d7da; color: #721c24; border: 1px solid #f5c6cb; }
        .info { background: #e2e3e5; padding: 15px; border-radius: 5px; margin: 10px 0; }
        .endpoint { font-family: monospace; background: #f8f9fa; padding: 10px; border-radius: 3px; margin: 5px 0; }
        .refresh-btn { background: #007bff; color: white; padding: 10px 20px; border: none; border-radius: 5px; cursor: pointer; }
        .refresh-btn:hover { background: #0056b3; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🤖 Facebook Messenger Bot</h1>
            <p>Status Dashboard</p>
        </div>
        
        <div class="status online">
            <strong>✅ Bot Status: ONLINE</strong>
            <p>Your Facebook bot is running and ready to receive messages.</p>
        </div>
        
        <div class="info">
            <h3>📡 Webhook Information</h3>
            <div class="endpoint">Webhook URL: <span id="webhook-url">Loading...</span></div>
            <div class="endpoint">Verify Token: my_secure_verify_token_456</div>
            <div class="endpoint">Health Check: <a href="/health" target="_blank">/health</a></div>
        </div>
        
        <div class="info">
            <h3>📊 Bot Statistics</h3>
            <p>Messages Received: <span id="message-count">0</span></p>
            <p>Last Activity: <span id="last-activity">Never</span></p>
        </div>
        
        <div class="info">
            <h3>🔧 Quick Actions</h3>
            <button class="refresh-btn" onclick="location.reload()">Refresh Status</button>
            <button class="refresh-btn" onclick="testWebhook()">Test Webhook</button>
        </div>
        
        <div class="info">
            <h3>📋 Quick Links</h3>
            <ul>
                <li><a href="/login" target="_blank">🔐 Facebook Login</a></li>
                <li><a href="/demo" target="_blank">🎬 Demo Page</a></li>
                <li><a href="/test-login" target="_blank">🧪 Test Login</a></li>
                <li><a href="/api/status" target="_blank">📊 API Status</a></li>
            </ul>
            
            <h3>📄 App Review Pages</h3>
            <ul>
                <li><a href="/privacy" target="_blank">🔒 Privacy Policy</a></li>
                <li><a href="/terms" target="_blank">📋 Terms of Service</a></li>
                <li><a href="/about" target="_blank">ℹ️ About This App</a></li>
            </ul>
        </div>
    </div>
    
    <script>
        // Get current URL for webhook
        document.getElementById('webhook-url').textContent = window.location.origin + '/webhook';
        
        // Load bot status
        fetch('/api/status')
            .then(response => response.json())
            .then(data => {
                document.getElementById('message-count').textContent = data.messages_received || 0;
                document.getElementById('last-activity').textContent = data.last_activity || 'Never';
            })
            .catch(error => console.error('Error loading status:', error));
        
        function testWebhook() {
            fetch('/webhook?hub.mode=subscribe&hub.verify_token=my_secure_verify_token_456&hub.challenge=test123')
                .then(response => response.text())
                .then(data => {
                    alert('Webhook test successful! Response: ' + data);
                })
                .catch(error => {
                    alert('Webhook test failed: ' + error);
                });
        }
    </script>
</body>
</html>`
    
    c.Header("Content-Type", "text/html")
    c.String(200, html)
}

// Get bot status API
func (fb *FacebookWebhook) getBotStatus(c *gin.Context) {
    status := gin.H{
        "status": "online",
        "messages_received": fb.messageCount,
        "last_activity": fb.lastActivity,
        "webhook_url": "https://fountainlike-ray-euphotic.ngrok-free.dev/webhook",
        "verify_token": "my_secure_verify_token_456",
    }
    c.JSON(200, status)
}

// Test webhook endpoint for debugging
func (fb *FacebookWebhook) testWebhook(c *gin.Context) {
    log.Println("=== TEST WEBHOOK CALLED ===")
    
    // Read the raw body
    body, err := io.ReadAll(c.Request.Body)
    if err != nil {
        log.Printf("Error reading body: %v", err)
        c.JSON(400, gin.H{"error": "Failed to read body"})
        return
    }
    
    log.Printf("Received webhook data: %s", string(body))
    
    // Try to parse as Facebook webhook
    var webhookReq WebhookRequest
    if err := json.Unmarshal(body, &webhookReq); err != nil {
        log.Printf("Error parsing webhook JSON: %v", err)
        log.Printf("Raw data: %s", string(body))
        c.JSON(400, gin.H{"error": "Invalid JSON format"})
        return
    }
    
    log.Printf("Parsed webhook: Object=%s, Entries=%d", webhookReq.Object, len(webhookReq.Entry))
    
    // Process messages
    for i, entry := range webhookReq.Entry {
        log.Printf("Entry %d: %d messages", i, len(entry.Messaging))
        for j, messaging := range entry.Messaging {
            senderID := messaging.Sender.ID
            messageText := messaging.Message.Text
            log.Printf("Message %d: From %s, Text: '%s'", j, senderID, messageText)
            
            if messageText != "" {
                // Send auto-reply
                go fb.sendAutoReply(senderID, messageText)
            }
        }
    }
    
    c.JSON(200, gin.H{"status": "ok", "processed": true})
}

// Handle page selection from frontend
func (fb *FacebookWebhook) selectPage(c *gin.Context) {
    var request struct {
        PageID   string `json:"page_id"`
        PageName string `json:"page_name"`
        Token    string `json:"token"`
    }
    
    if err := c.BindJSON(&request); err != nil {
        log.Printf("Error parsing page selection request: %v", err)
        c.JSON(400, gin.H{"error": "Invalid request format"})
        return
    }
    
    log.Printf("Page selected: %s (ID: %s)", request.PageName, request.PageID)
    
    // Here you would typically:
    // 1. Validate the page access token
    // 2. Store the page configuration
    // 3. Update bot settings
    
    // For now, just log the selection
    response := gin.H{
        "status": "success",
        "message": fmt.Sprintf("Page '%s' selected successfully!", request.PageName),
        "page_id": request.PageID,
        "page_name": request.PageName,
        "bot_ready": true,
    }
    
    c.JSON(200, response)
}