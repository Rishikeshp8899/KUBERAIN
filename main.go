package main

import (
	"fmt"
	"go-mvc-app/auth"
	"go-mvc-app/controllers"
	"go-mvc-app/database"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	database.InitDB()
	router := gin.Default()

	// ==========================================
	// PUBLIC WEB PAGES & CLIENT APIS
	// ==========================================

	// Renders the main homepage
	router.GET("/", controllers.HomePageHandler)

	// Displays product catalog and offerings
	router.GET("/products", controllers.ProductsPageHandler)

	// Displays company services
	router.GET("/services", controllers.ServicesPageHandler)

	// Renders the Request for Quote (RFQ) submission form
	router.GET("/rfq", controllers.RFQPageHandler)

	// Processes incoming public RFQ form submissions
	router.POST("/submit-rfq", controllers.SubmitRFQHandler)

	// Renders the public SME supplier onboarding page
	router.GET("/smes-onboarding", controllers.PublicSMEOnboarding)

	// Displays company "About Us" information
	router.GET("/about", controllers.AboutUsPageHandler)

	// Displays compliance details and certifications
	router.GET("/compliance", controllers.ComplianceHandler)

	// Shows the public SME network directory overview
	router.GET("/sme-network", controllers.SmeNwtworkHandler)

	// API endpoint for public SME registration submissions
	router.POST("/suppliers/register", controllers.SMESubmitHandler)

	// ==========================================
	// ADMIN AUTHENTICATION & PROTECTED ROUTES
	// ==========================================

	admin := router.Group("/admin")

	// Handles admin login page and authentication requests
	admin.Any("/login", controllers.AdminLoginHandler)

	// Destroys admin session and logs the user out
	admin.Any("/logout", controllers.AdminLogoutHandler)

	protectedAdmin := admin.Group("/")
	protectedAdmin.Use(auth.RequireAdminAuthGin())

	// --- RFQ MANAGEMENT ---

	// Displays and manages admin RFQ listings
	protectedAdmin.GET("/rfqs", controllers.AdminRFQsHandler)

	// Updates the status of an RFQ
	protectedAdmin.POST("/rfqs/update-rfq-status", controllers.AdminUpdateRFQStatusHandler)

	// Handles RFQ detail view, matching logic, and status updates
	protectedAdmin.POST("/rfqs/update-status", controllers.AdminRFQDetailAndMatchHandler)

	// Migrated to native Gin (*gin.Context) so c.Param("id") works
	protectedAdmin.GET("/rfqs/screenshot/:id", controllers.AdminRFQDetailAndMatchScreenshotHandler)

	// --- SME & SUPPLIER MANAGEMENT ---

	// Displays admin view of SME suppliers
	protectedAdmin.GET("/sme", controllers.AdminSMEHandler)

	// Handles adding a new SME supplier through the admin panel
	protectedAdmin.POST("/add-sme", controllers.AdminAddSMEHandler)

	// Updates SME status related to RFQs
	protectedAdmin.POST("/rfqs/update-sme-status", controllers.AdminUpdateSMEStatusHandler)

	// API handler for supplier onboarding status
	protectedAdmin.GET("/sme/onboarding-status", controllers.APISuppliersHandler)

	// Renders detailed view for a specific supplier
	protectedAdmin.GET("/sme/details", controllers.RenderSupplierDetailsPage)

	// Renders the supplier onboarding workflow page
	protectedAdmin.GET("/sme/onboarding", controllers.RenderOnboardingPage)

	protectedAdmin.GET("/work-packages/:id/suppliers", controllers.HandleGetWorkPackageSuppliers)

	protectedAdmin.POST("/suppliers/status/:id/:status", controllers.HandleUpdateSupplierStatus)

	protectedAdmin.GET("/suppliers/status/:id/:status", controllers.HandleUpdateSupplierStatus)

	protectedAdmin.POST("/sme/onboarding-status", controllers.AdminUpdateSMEStatusPostHandler)

	// --- WORK PACKAGES ---

	// Handles work packages filtered by status and pagination
	protectedAdmin.GET("/work-packages/status", controllers.AdminWorkPackageDetailsHandler)

	// Sends communication/messages within a specific work package
	protectedAdmin.POST("/work-packages/messages/add", controllers.AdminSendCommunicationHandler)

	// API handler for listing and managing work packages
	protectedAdmin.GET("/work-packages", controllers.APIWorkPackagesHandler)

	// Renders general work package details view
	protectedAdmin.GET("/work-packages/details", controllers.RenderDetails)

	// Renders the detailed management page for a specific work package by ID
	protectedAdmin.GET("/work-packages/:id", controllers.RenderWorkPackageDetailsPage)

	// --- PAYMENTS & ESCROW ---

	// Displays the double-entry payment ledger and escrow records
	protectedAdmin.GET("/payments", controllers.AdminPaymentsHandler)

	// Handles adding a new manual payment entry or multi-SME payout split
	protectedAdmin.POST("/payments/add", controllers.AdminAddPaymentHandler)

	// Updates payment and escrow status records
	protectedAdmin.POST("/update-payment-status", controllers.AdminUpdatePaymentStatusHandler)

	// --- COMPLIANCE & QUALITY AUDITS ---

	// Manages compliance records and audits in the admin panel
	protectedAdmin.GET("/compliance", controllers.AdminComplianceHandler)

	// Manages quality audit listings and records
	protectedAdmin.GET("/quality-audit", controllers.AdminQualityAuditHandler)

	// Handles the creation of a new audit record
	protectedAdmin.POST("/audit/create", controllers.HandleCreateAudit)

	// Renders the form to add a new quality audit
	protectedAdmin.GET("/audit-form/add", controllers.GetAddAuditFormHandler)

	protectedAdmin.GET("/work/quality/:id", controllers.ViewAllPreviousAudits)

	// --- DISPATCH & LOGISTICS ---

	// Manages overall dispatch and logistics operations
	protectedAdmin.GET("/work/packages", controllers.AdminDispatchHandler)

	// Renders the dispatch tracking page for a specific project ID
	protectedAdmin.GET("/work/packages/:id", controllers.RenderDispatchPerProjectPage)

	// File download and supplier matching endpoints
	protectedAdmin.POST("/download", controllers.DownloadUploadedFilePOST)
	protectedAdmin.GET("/suppliers/matching", controllers.GetMatchingSuppliers)
	protectedAdmin.POST("/work-packages/:id/add-suppliers", controllers.AddWorkPackageSuppliers)

	// ==========================================
	// STATIC & VIEW ASSETS
	// ==========================================

	// Serves static files (CSS, JavaScript, images)
	router.Static("/static", "./static")

	// Serves template views assets
	router.Static("/views", "./views")

	// Server Initialization
	port := ":9091"
	fmt.Printf("Richim Valve Admin Portal running at http://localhost%s\n", port)
	log.Fatal(router.Run(port))
}
