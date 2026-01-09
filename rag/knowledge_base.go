package rag

// GetSupportArticles returns the Cabify customer support knowledge base (18 articles)
func GetSupportArticles() []Article {
	return []Article{
		// Fares & Pricing (4 articles)
		{
			ID:       "fares-001",
			Title:    "How Cabify Pricing Works",
			Content:  "Cabify uses transparent upfront pricing. Before requesting a ride, you'll see the estimated fare based on distance, time, and current demand. Fares include base fare, per-kilometer charge, per-minute charge, and booking fee. No hidden costs - the price you see is what you pay unless you change the destination during the ride. We accept credit/debit cards, PayPal, and cash (in select cities). Receipts are automatically sent to your email after each trip.",
			Category: "fares",
			Tags:     []string{"pricing", "fare", "cost", "payment"},
		},
		{
			ID:       "fares-002",
			Title:    "Surge Pricing and High Demand",
			Content:  "During peak hours or high demand periods, dynamic pricing may apply to balance supply and demand. The app will clearly show if surge pricing is active before you confirm your ride. You can choose to wait for prices to normalize or proceed with the current fare. We always show the total estimated cost upfront - no surprises. Track demand in real-time through the app's heat map feature.",
			Category: "fares",
			Tags:     []string{"surge", "dynamic pricing", "peak hours", "demand"},
		},
		{
			ID:       "fares-003",
			Title:    "Payment Methods and Billing",
			Content:  "Cabify accepts Visa, Mastercard, American Express, PayPal, and cash (where available). Add your payment method in the app under Menu > Payment Methods. Your primary card is charged automatically after each ride. If payment fails, you'll receive a notification to update your payment info. All receipts are sent via email and stored in Menu > Trip History. For Cabify Business users, rides can be billed directly to your company account.",
			Category: "fares",
			Tags:     []string{"payment", "billing", "credit card", "receipt"},
		},
		{
			ID:       "fares-004",
			Title:    "Refunds and Fare Adjustments",
			Content:  "If you believe you were incorrectly charged, submit a fare review through Menu > Trip History > Select Trip > Report Issue. Our team reviews requests within 24 hours. Common reasons for adjustments include incorrect route, unexpected tolls, or technical errors. Refunds are processed to your original payment method within 5-7 business days. For Cabify Business users, refund policies may vary based on your company's agreement.",
			Category: "fares",
			Tags:     []string{"refund", "adjustment", "dispute", "overcharge"},
		},

		// Rides & Booking (4 articles)
		{
			ID:       "rides-001",
			Title:    "How to Request a Ride",
			Content:  "Open the Cabify app and enter your destination. The app will automatically detect your current location or you can adjust the pickup point. Choose your preferred ride type (standard, premium, or accessible). Review the upfront fare estimate and confirm your request. You'll see your driver's photo, name, vehicle details, and ETA in real-time. Track your driver's arrival on the map. You can contact your driver directly through the app if needed.",
			Category: "rides",
			Tags:     []string{"booking", "request", "pickup", "destination"},
		},
		{
			ID:       "rides-002",
			Title:    "Cancellation Policy",
			Content:  "You can cancel a ride any time before the driver arrives without charge if cancelled within 2 minutes of booking. After 2 minutes, a cancellation fee may apply if the driver is already en route. If your driver doesn't arrive within 10 minutes of the estimated time, you can cancel without fee. Repeated cancellations may impact your rider rating. No-show fees apply if the driver waits more than 5 minutes at pickup.",
			Category: "rides",
			Tags:     []string{"cancel", "cancellation", "fee", "policy"},
		},
		{
			ID:       "rides-003",
			Title:    "Ride Types and Vehicle Options",
			Content:  "Cabify offers multiple ride types to suit your needs. Standard provides everyday reliable transportation. Premium offers high-end vehicles for special occasions. Cabify XL accommodates groups up to 6 passengers. Accessible vehicles have wheelchair access and specialized equipment. Cabify Kids includes child safety seats. Availability varies by city. You can see available options and pricing when requesting a ride in the app.",
			Category: "rides",
			Tags:     []string{"vehicle", "ride types", "premium", "accessibility"},
		},
		{
			ID:       "rides-004",
			Title:    "Scheduled Rides and Reservations",
			Content:  "Schedule rides up to 30 days in advance. Tap the clock icon when entering your destination to set date and time. Scheduled rides guarantee pickup within 15 minutes of your requested time. You'll receive confirmation immediately and a reminder 30 minutes before pickup. The fare is locked at booking for scheduled rides. Cancel scheduled rides up to 1 hour before pickup without charge.",
			Category: "rides",
			Tags:     []string{"schedule", "advance", "reservation", "future ride"},
		},

		// Safety & Security (4 articles)
		{
			ID:       "safety-001",
			Title:    "Safety Features and Emergency Button",
			Content:  "Your safety is our priority. Every ride includes GPS tracking, driver verification, and the ability to share your trip in real-time with trusted contacts. The Safety Button in the app provides quick access to emergency services and allows you to alert Cabify support immediately. Your location is shared automatically when you use the emergency feature. All drivers undergo background checks and vehicle inspections. Report any safety concerns directly through the app.",
			Category: "safety",
			Tags:     []string{"emergency", "safety", "security", "tracking"},
		},
		{
			ID:       "safety-002",
			Title:    "Sharing Your Trip with Friends",
			Content:  "Share your ride status with trusted contacts for added security. Tap 'Share Trip' in the app during your ride and select contacts from your phone. They'll receive a link to track your route in real-time, see driver details, and view your ETA. Trip sharing ends automatically when you arrive. You can stop sharing at any time. Emergency contacts can be pre-configured in Menu > Safety for one-tap sharing.",
			Category: "safety",
			Tags:     []string{"share", "tracking", "friends", "family"},
		},
		{
			ID:       "safety-003",
			Title:    "Driver Verification and Background Checks",
			Content:  "Every Cabify driver must pass comprehensive background checks including criminal record verification, driving history review, and vehicle inspection. Drivers are required to maintain valid insurance, proper licensing, and regular vehicle maintenance. All driver profiles show photo, name, vehicle details, and rating. You can verify your driver's identity when they arrive by checking their photo and license plate in the app.",
			Category: "safety",
			Tags:     []string{"driver", "verification", "background check", "trust"},
		},
		{
			ID:       "safety-004",
			Title:    "Lost Items and Found Property",
			Content:  "If you left something in a Cabify vehicle, report it immediately through Menu > Trip History > Select Trip > I Lost an Item. Provide details about the item and where you were seated. We'll connect you with your driver to arrange return. For valuable items, meet in a public place. Cabify is not responsible for lost items but we'll help facilitate return. Drivers who return items may charge a reasonable delivery fee.",
			Category: "safety",
			Tags:     []string{"lost", "found", "items", "left behind"},
		},

		// Account & App (3 articles)
		{
			ID:       "account-001",
			Title:    "Creating Your Cabify Account",
			Content:  "Download the Cabify app from the App Store or Google Play. Sign up with your phone number - we'll send a verification code via SMS. Add your name, email, and payment method to complete setup. You can also sign up with Google or Apple ID for faster registration. All rides are linked to your phone number. Update your profile anytime in Menu > Profile. Add multiple payment methods and emergency contacts for convenience.",
			Category: "account",
			Tags:     []string{"signup", "registration", "account", "profile"},
		},
		{
			ID:       "account-002",
			Title:    "Managing Payment Methods",
			Content:  "Add or remove payment methods in Menu > Payment Methods. Tap Add Card to enter new credit/debit card details. You can save multiple cards and set a primary payment method. PayPal accounts can be linked for seamless payments. Update expired cards before your next ride to avoid payment issues. For security, only the last 4 digits of cards are displayed. All payment data is encrypted and PCI compliant.",
			Category: "account",
			Tags:     []string{"payment", "cards", "billing", "methods"},
		},
		{
			ID:       "account-003",
			Title:    "App Issues and Troubleshooting",
			Content:  "If the app isn't working properly, try these steps: 1) Check your internet connection (WiFi or mobile data). 2) Update to the latest app version from the store. 3) Restart the app and your device. 4) Clear the app cache in Settings. 5) Reinstall the app if issues persist. For location issues, enable Location Services in your phone settings. Check that Cabify has permission to access your location always for best experience. Contact support if problems continue.",
			Category: "account",
			Tags:     []string{"troubleshooting", "app", "issues", "technical"},
		},

		// Drivers & Ratings (3 articles)
		{
			ID:       "drivers-001",
			Title:    "Driver Ratings and Feedback",
			Content:  "Rate your driver after each ride on a 5-star scale. Your rating helps maintain service quality and provides feedback to drivers. Add comments to explain your rating - constructive feedback helps drivers improve. Low ratings are reviewed by our team to identify issues. Drivers with consistently low ratings may be suspended. You can also report specific issues like unsafe driving, cleanliness, or route problems separately from ratings.",
			Category: "drivers",
			Tags:     []string{"rating", "feedback", "review", "driver quality"},
		},
		{
			ID:       "drivers-002",
			Title:    "Becoming a Cabify Driver",
			Content:  "Interested in driving with Cabify? Requirements include: valid driver's license (minimum 2 years), clean driving record, vehicle inspection certificate, and insurance. Apply at cabify.com/drive with your documents. Complete online training and pass a background check. Once approved, activate your account and start accepting rides. Drivers earn competitive rates with weekly direct deposits. Access driver support 24/7 through the driver app.",
			Category: "drivers",
			Tags:     []string{"driver", "partner", "requirements", "join"},
		},
		{
			ID:       "drivers-003",
			Title:    "Tipping Your Driver",
			Content:  "Tipping is optional but appreciated. You can tip through the app after your ride - 100% goes to your driver. Suggested amounts are 10%, 15%, or 20% of the fare, or choose a custom amount. Cash tips are also accepted if you prefer. Drivers can see that you tipped but not the specific amount. Tips are separate from the ride fare and are paid in addition to the driver's earnings. No tip is required for excellent service, but it's a great way to show appreciation.",
			Category: "drivers",
			Tags:     []string{"tip", "gratuity", "driver payment", "appreciation"},
		},
	}
}
