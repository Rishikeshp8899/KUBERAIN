package controllers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"go-mvc-app/auth"
	"go-mvc-app/config"
	"go-mvc-app/models"
	"go-mvc-app/utility"
	"html/template"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func renderAdminView(c *gin.Context, pageFile string, data interface{}) {
	layoutPath := filepath.Join("views", "layouts", "admin.html")
	pagePath := filepath.Join("views", "pages", pageFile)

	tmpl, err := template.ParseFiles(layoutPath, pagePath)
	if err != nil {
		log.Printf("[ERROR] Template parsing failed (%s): %v", pageFile, err)
		c.String(http.StatusInternalServerError, "Internal Server Error")
		return
	}

	if err := tmpl.Execute(c.Writer, data); err != nil {
		log.Printf("[ERROR] Template execution failed (%s): %v", pageFile, err)
	}
}

// AdminRFQsHandler handles GET /admin/rfqs
func AdminRFQsHandler(c *gin.Context) {
	adminEmail := config.GetAdminEmail(c.Request)
	rfqs, err := models.GetAllRFQs()
	if err != nil {
		rfqs = []models.RFQ{}
	}

	data := map[string]interface{}{
		"Title":      "RFQ Monitoring Desk",
		"AdminEmail": adminEmail,
		"Page":       "rfqs",
		"RFQs":       rfqs,
	}

	renderAdminView(c, "admin_rfqs.html", data)
}

// AdminSMEHandler handles GET /admin/sme
func AdminSMEHandler(c *gin.Context) {
	filter := c.Query("filter") // "all", "approved", "pending"
	if filter == "" {
		filter = "all"
	}

	search := c.Query("search")

	page, err := strconv.Atoi(c.Query("page"))
	if err != nil || page < 1 {
		page = 1
	}
	pageSize := 10

	paginatedData, err := models.GetPaginatedSuppliers(filter, search, page, pageSize)
	if err != nil {
		log.Printf("[ERROR] [AdminSMEHandler] Failed to load paginated suppliers: %v", err)
		paginatedData = models.PaginatedResult{
			Suppliers:   []models.Supplier{},
			TotalPages:  1,
			CurrentPage: 1,
			Filter:      filter,
			Search:      search,
		}
	}

	data := map[string]interface{}{
		"Title":      "SME Supplier Directory",
		"Page":       "sme",
		"Suppliers":  paginatedData.Suppliers,
		"Pagination": paginatedData,
		"Filter":     filter,
		"Search":     search,
	}

	renderAdminView(c, "admin_sme.html", data)
}

// AdminAddSMEHandler handles POST /admin/add-sme
func AdminAddSMEHandler(c *gin.Context) {
	workerCount, _ := strconv.Atoi(c.PostForm("worker_count"))
	isVerifiedVal := c.PostForm("is_verified")
	isVerified := isVerifiedVal == "true" || isVerifiedVal == "on"

	supplier := models.Supplier{
		CompanyName:         c.PostForm("company_name"),
		ContactEmail:        c.PostForm("contact_email"),
		Phone:               c.PostForm("phone"),
		City:                c.PostForm("city"),
		State:               c.PostForm("state"),
		GSTNumber:           c.PostForm("gst_number"),
		MSMERegNumber:       c.PostForm("msme_reg_number"),
		ISOStandard:         c.PostForm("iso_standard"),
		IsVerified:          isVerified,
		WorkerCount:         workerCount,
		CapabilitiesSummary: c.PostForm("capabilities_summary"),
	}

	if err := models.CreateSMESupplier(supplier); err != nil {
		log.Printf("[ERROR] Failed to create SME supplier: %v", err)
	}

	c.Redirect(http.StatusSeeOther, "/admin/sme")
}

// AdminUpdateSMEStatusHandler handles POST /admin/rfqs/update-sme-status
func AdminUpdateSMEStatusHandler(c *gin.Context) {
	smeIDStr := c.PostForm("sme_id")
	isVerifiedStr := c.PostForm("is_verified")

	smeID, err := strconv.ParseInt(smeIDStr, 10, 64)
	if err == nil && smeID > 0 {
		isVerified := isVerifiedStr == "true" || isVerifiedStr == "1"
		_ = models.UpdateSMEVerificationStatus(smeID, isVerified)
	}

	c.Redirect(http.StatusSeeOther, "/admin/rfqs")
}

// AdminUpdateSMEStatusPostHandler handles POST /admin/rfqs/update-sme-status
func AdminUpdateSMEStatusPostHandler(c *gin.Context) {
	isVerifiedStr := c.PostForm("is_verified")

	pageStr := c.DefaultQuery("page", c.PostForm("page"))
	limitStr := c.DefaultQuery("limit", c.PostForm("limit"))

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	offset := (page - 1) * limit

	suppliers, totalCount, err := models.GetAllSuppliersByVerification(isVerifiedStr, limit, offset)
	if err != nil {
		log.Printf("[ERROR] Failed to fetch suppliers after update: %v", err)
		c.Redirect(http.StatusSeeOther, "/admin/rfqs")
		return
	}

	totalPages := (totalCount + limit - 1) / limit
	if totalPages < 1 && totalCount == 0 {
		totalPages = 0
	}

	c.JSON(http.StatusOK, gin.H{
		"suppliers": suppliers,
		"pagination": gin.H{
			"page":        page,
			"limit":       limit,
			"total_count": totalCount,
			"total_pages": totalPages,
		},
	})
}

// AdminPaymentsHandler handles GET /admin/payments
func AdminPaymentsHandler(c *gin.Context) {
	adminEmail := config.GetAdminEmail(c.Request)
	payments, err := models.GetPaymentLedger()

	log.Printf("[INFO] [AdminPaymentsHandler] Retrieved %d payment records for admin: %s", len(payments), adminEmail)

	if err != nil {
		payments = []models.PaymentTrackerLog{}
	}

	data := map[string]interface{}{
		"Title":      "Double-Entry Payment Ledger",
		"AdminEmail": adminEmail,
		"Page":       "payments",
		"Payments":   payments,
	}

	renderAdminView(c, "admin_payment.html", data)
}

// AdminUpdatePaymentStatusHandler handles POST /admin/update-payment-status
func AdminUpdatePaymentStatusHandler(c *gin.Context) {
	paymentIDStr := c.PostForm("payment_id")
	clientStatus := c.PostForm("client_paid_status")
	supplierStatus := c.PostForm("supplier_paid_status")

	paymentID, err := strconv.ParseInt(paymentIDStr, 10, 64)
	if err == nil && paymentID > 0 {
		_ = models.UpdatePaymentStatus(int(paymentID), clientStatus, supplierStatus)
	}

	c.Redirect(http.StatusSeeOther, "/admin/payments")
}

// AdminDispatchHandler handles GET /admin/work/packages
func AdminDispatchHandler(c *gin.Context) {
	adminEmail := config.GetAdminEmail(c.Request)

	packages, err := models.GetWorkPackages()
	if err != nil {
		packages = []models.WorkPackage{}
	}

	data := map[string]interface{}{
		"Title":        "Work Package Dispatch & Bidding",
		"AdminEmail":   adminEmail,
		"Page":         "dispatch",
		"WorkPackages": packages,
	}

	renderAdminView(c, "admin_dispatch.html", data)
}

// AdminComplianceHandler handles GET /admin/compliance
func AdminComplianceHandler(c *gin.Context) {
	adminEmail := config.GetAdminEmail(c.Request)

	flaggedLogs, err := models.GetFlaggedCommunicationLogs()
	if err != nil {
		flaggedLogs = []models.FlaggedLog{}
	}

	mtcCerts, err := models.GetMaterialCertificates()
	if err != nil {
		mtcCerts = []models.MaterialCertificate{}
	}

	data := map[string]interface{}{
		"Title":           "Quality & Shield Compliance",
		"AdminEmail":      adminEmail,
		"Page":            "compliance",
		"FlaggedLogs":     flaggedLogs,
		"MTCCertificates": mtcCerts,
	}

	renderAdminView(c, "admin_compliance.html", data)
}

// AdminLoginHandler handles GET and POST /admin/login
func AdminLoginHandler(c *gin.Context) {
	if c.Request.Method == http.MethodGet {
		cookie, err := c.Cookie(auth.SessionCookieName)
		if err == nil && cookie != "" {
			c.Redirect(http.StatusSeeOther, "/admin/rfqs")
			return
		}

		tmpl, err := template.ParseFiles("views/pages/admin_login.html")
		if err != nil {
			c.String(http.StatusInternalServerError, "Login Template Error: "+err.Error())
			return
		}

		data := map[string]interface{}{
			"Error": c.Query("error"),
		}
		_ = tmpl.Execute(c.Writer, data)
		return
	}

	if c.Request.Method == http.MethodPost {
		email := c.PostForm("email")
		password := c.PostForm("password")

		if email == "" || password == "" {
			c.Redirect(http.StatusSeeOther, "/admin/login?error=missing_fields")
			return
		}

		admin, err := models.AuthenticateAdmin(email, password)
		if err != nil {
			c.Redirect(http.StatusSeeOther, "/admin/login?error=invalid_credentials")
			return
		}

		auth.SetAuthCookie(c.Writer, admin.Email)
		c.Redirect(http.StatusSeeOther, "/admin/rfqs")
		return
	}

	c.String(http.StatusMethodNotAllowed, "Method Not Allowed")
}

// AdminLogoutHandler clears user session and redirects to login
func AdminLogoutHandler(c *gin.Context) {
	auth.ClearAuthCookie(c.Writer)
	c.Redirect(http.StatusSeeOther, "/admin/login?status=logged_out")
}

// AdminSMEPaginatedHandler renders paginated SME view
func AdminSMEPaginatedHandler(c *gin.Context) {
	filter := c.Query("filter")
	if filter == "" {
		filter = "all"
	}

	search := c.Query("search")

	page, err := strconv.Atoi(c.Query("page"))
	if err != nil || page < 1 {
		page = 1
	}
	pageSize := 6

	paginatedData, err := models.GetPaginatedSuppliers(filter, search, page, pageSize)
	if err != nil {
		log.Printf("[ERROR] [AdminSMEPaginatedHandler] Failed to load paginated suppliers: %v", err)
		paginatedData = models.PaginatedResult{
			Suppliers:   []models.Supplier{},
			TotalPages:  1,
			CurrentPage: 1,
			Filter:      filter,
			Search:      search,
		}
	}

	data := map[string]interface{}{
		"Title":      "SME Supplier Directory",
		"Page":       "sme",
		"Suppliers":  paginatedData.Suppliers,
		"Pagination": paginatedData,
		"Filter":     filter,
		"Search":     search,
	}

	renderAdminView(c, "admin_rfq_detail.html", data)
}

// AdminWorkPackageDetailsHandler handles GET /admin/work-packages/details?id=X
func AdminWorkPackageDetailsHandler(c *gin.Context) {
	wpID, err := strconv.Atoi(c.Query("id"))
	if err != nil || wpID < 1 {
		c.Redirect(http.StatusSeeOther, "/admin/work-packages")
		return
	}
	log.Printf("[INFO] [AdminWorkPackageDetailsHandler] Fetching details for Work Package ID: %d", wpID)

	details, err := models.GetWorkPackageCompleteDetails(wpID)
	if err != nil {
		log.Printf("[ERROR] [AdminWorkPackageDetailsHandler] Failed to load details: %v", err)
		c.Redirect(http.StatusSeeOther, "/admin/work/packages")
		return
	}
	log.Printf("[SUCCESS] [AdminWorkPackageDetailsHandler] Successfully retrieved details for Work Package ID: %d", wpID)

	data := map[string]interface{}{
		"Title":   "Work Package Execution Hub - WP-#" + strconv.Itoa(wpID),
		"Details": details,
	}

	renderAdminView(c, "admin_work_package_details.html", data)
}

// AdminSendCommunicationHandler handles POST /admin/work-packages/messages/add
func AdminSendCommunicationHandler(c *gin.Context) {
	if err := c.Request.ParseForm(); err != nil {
		c.String(http.StatusBadRequest, "Bad Request")
		return
	}

	wpID, _ := strconv.Atoi(c.PostForm("work_package_id"))
	senderRole := c.PostForm("sender_role")
	message := c.PostForm("message")

	if wpID > 0 && message != "" {
		if err := models.AddSecureMessage(wpID, senderRole, 1, message); err != nil {
			log.Printf("[ERROR] Failed to save secure message: %v", err)
		}
	}

	c.Redirect(http.StatusSeeOther, "/admin/work-packages/details?id="+strconv.Itoa(wpID))
}

// AdminPaymentLedgerHandler handles GET /admin/payments with project filtering
func AdminPaymentLedgerHandler(c *gin.Context) {
	page := 1
	status := c.Query("status")
	if status == "" {
		status = "all"
	}

	selectedPackageID, _ := strconv.Atoi(c.Query("id"))

	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	payments, err := models.GetPaymentLedger()
	if err != nil {
		log.Printf("[ERROR] [AdminPaymentLedgerHandler] Failed to fetch payments: %v", err)
		payments = []models.PaymentTrackerLog{}
	}

	workPackage, _, err := models.GetPaginatedWorkPackages(page, status)
	if err != nil {
		log.Printf("[WARN] [AdminPaymentLedgerHandler] Failed to load work packages dropdown: %v", err)
	}

	data := map[string]interface{}{
		"Title":             "Double-Entry Payment Ledger",
		"Payments":          payments,
		"WorkPackages":      workPackage,
		"SelectedPackageID": selectedPackageID,
	}

	renderAdminView(c, "admin_payment.html", data)
}

// AdminAddPaymentHandler handles POST /admin/payments/add
func AdminAddPaymentHandler(c *gin.Context) {
	log.Printf("[INFO] [AdminAddPaymentHandler] Received %s request from %s", c.Request.Method, c.ClientIP())

	if err := c.Request.ParseForm(); err != nil {
		log.Printf("[ERROR] [AdminAddPaymentHandler] Failed to parse form: %v", err)
		c.String(http.StatusBadRequest, "Bad Request")
		return
	}

	wpID, err := strconv.Atoi(c.PostForm("work_package_id"))
	if err != nil {
		log.Printf("[WARN] [AdminAddPaymentHandler] Invalid work_package_id '%s': %v", c.PostForm("work_package_id"), err)
	}

	clientAmt, err := strconv.ParseFloat(c.PostForm("client_amount_usd"), 64)
	if err != nil {
		log.Printf("[WARN] [AdminAddPaymentHandler] Invalid client_amount_usd '%s': %v", c.PostForm("client_amount_usd"), err)
	}
	clientStatus := c.PostForm("client_paid_status")
	clientDate := c.PostForm("client_paid_date")

	supplierAmt, err := strconv.ParseFloat(c.PostForm("supplier_amount_usd"), 64)
	if err != nil {
		log.Printf("[WARN] [AdminAddPaymentHandler] Invalid supplier_amount_usd '%s': %v", c.PostForm("supplier_amount_usd"), err)
	}
	supplierStatus := c.PostForm("supplier_paid_status")
	supplierDate := c.PostForm("supplier_paid_date")
	notes := c.PostForm("notes")

	if wpID > 0 {
		log.Printf("[INFO] [AdminAddPaymentHandler] Attempting to insert payment record for work_package_id=%d", wpID)
		if err := models.InsertPaymentRecord(
			wpID, clientAmt, clientStatus, clientDate,
			supplierAmt, supplierStatus, supplierDate, notes,
		); err != nil {
			log.Printf("[ERROR] [AdminAddPaymentHandler] Failed to insert payment for work_package_id=%d: %v", wpID, err)
		} else {
			log.Printf("[INFO] [AdminAddPaymentHandler] Successfully inserted payment record for work_package_id=%d", wpID)
		}
	} else {
		log.Printf("[WARN] [AdminAddPaymentHandler] Skipped database insertion due to invalid work_package_id: %d", wpID)
	}

	c.Redirect(http.StatusSeeOther, "/admin/payments")
}

// APISuppliersHandler returns paginated & filtered SME suppliers as JSON
func APISuppliersHandler(c *gin.Context) {
	page := 1
	filter := "all"
	search := ""

	var payload struct {
		Page   int    `json:"page"`
		Filter string `json:"filter"`
		Search string `json:"search"`
	}
	if err := c.ShouldBindJSON(&payload); err == nil {
		if payload.Page > 0 {
			page = payload.Page
		}
		if payload.Filter != "" {
			filter = payload.Filter
		}
		search = payload.Search
	}

	suppliers, err := models.GetAllSuppliersPaginatedWithFilter(page, filter, search)
	if err != nil {
		c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"error":   "failed to fetch suppliers",
		})
		return
	}

	c.JSON(http.StatusOK, map[string]interface{}{
		"success":   true,
		"suppliers": suppliers,
		"page":      page,
		"filter":    filter,
		"search":    search,
	})
}

// APIWorkPackagesHandler returns work packages as JSON
func APIWorkPackagesHandler(c *gin.Context) {
	log.Printf("[DEBUG] [APIWorkPackagesHandler] Request received from %s", c.ClientIP())
	status := c.Query("status")

	workPackages, err := models.GetAllWorkPackagesForDropdown(status)
	if err != nil {
		log.Printf("[ERROR] [APIWorkPackagesHandler] Failed to fetch work packages: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch work packages"})
		return
	}

	log.Printf("[SUCCESS] [APIWorkPackagesHandler] Successfully encoding %d work packages to JSON", len(workPackages))
	c.JSON(http.StatusOK, workPackages)
}

// AdminUpdateRFQStatusHandler handles POST /admin/rfqs/update-rfq-status
func AdminUpdateRFQStatusHandler(c *gin.Context) {
	log.Printf("[INFO] [AdminUpdateRFQStatusHandler] Incoming request: Method=%s, RemoteAddr=%s, Path=%s", c.Request.Method, c.ClientIP(), c.Request.URL.Path)

	rfqIDStr := c.PostForm("rfq_id")
	status := c.PostForm("status")
	log.Printf("[INFO] [AdminUpdateRFQStatusHandler] Form payload extracted: rfq_id='%s', status='%s'", rfqIDStr, status)

	rfqID, err := strconv.ParseInt(rfqIDStr, 10, 64)
	if err != nil || rfqID <= 0 || status == "" {
		log.Printf("[ERROR] [AdminUpdateRFQStatusHandler] Invalid inputs: parsed_rfq_id=%d, parse_err=%v, status='%s'", rfqID, err, status)
	} else {
		log.Printf("[INFO] [AdminUpdateRFQStatusHandler] Executing DB update for RFQ ID=%d with new status='%s'", rfqID, status)
		if updateErr := models.UpdateRFQStatus(int(rfqID), status); updateErr != nil {
			log.Printf("[ERROR] [AdminUpdateRFQStatusHandler] Failed to update RFQ status in DB: %v", updateErr)
		} else {
			log.Printf("[SUCCESS] [AdminUpdateRFQStatusHandler] Successfully updated RFQ ID=%d to status='%s'", rfqID, status)

			if status == "accept" {
				log.Printf("[INFO] [AdminUpdateRFQStatusHandler] Status is 'Approved'. Triggering Work Package creation for RFQ ID=%d...", rfqID)
				if wpErr := models.CreateWorkPackageFromRFQ(int(rfqID)); wpErr != nil {
					log.Printf("[ERROR] [AdminUpdateRFQStatusHandler] Failed to create Work Package from RFQ ID=%d: %v", rfqID, wpErr)
				} else {
					log.Printf("[SUCCESS] [AdminUpdateRFQStatusHandler] Work Package successfully created for RFQ ID=%d", rfqID)
				}
			}
		}
	}

	rfqs, err := models.GetAllRFQs()
	if err != nil {
		log.Printf("[ERROR] [AdminUpdateRFQStatusHandler] Failed to fetch RFQs from DB: %v", err)
		rfqs = []models.RFQ{}
	}

	adminEmail := config.GetAdminEmail(c.Request)
	data := map[string]interface{}{
		"Title":      "RFQ Monitoring Desk",
		"AdminEmail": adminEmail,
		"Page":       "rfqs",
		"RFQs":       rfqs,
	}

	renderAdminView(c, "admin_rfqs.html", data)
	log.Printf("[SUCCESS] [AdminUpdateRFQStatusHandler] Completed processing request for RFQ ID=%s", rfqIDStr)
}

// AdminQualityAuditHandler renders the Multi-SME Quality Audit & Compliance Shield view
func AdminQualityAuditHandler(c *gin.Context) {
	log.Printf("[INFO] [AdminQualityAuditHandler] Incoming request: Method=%s, Path=%s", c.Request.Method, c.Request.URL.Path)

	inspections, err := models.GetQualityInspections()
	if err != nil {
		log.Printf("[ERROR] [AdminQualityAuditHandler] Failed to load inspections: %v", err)
		inspections = []models.QualityInspection{}
	}

	mtcs, err := models.GetMTCCertificates()
	if err != nil {
		log.Printf("[ERROR] [AdminQualityAuditHandler] Failed to load MTCs: %v", err)
		mtcs = []models.MaterialCertificate{}
	}

	flaggedLogs, err := models.GetFlaggedCommunicationLogs()
	if err != nil {
		log.Printf("[ERROR] [AdminQualityAuditHandler] Failed to load flagged logs: %v", err)
		flaggedLogs = []models.FlaggedLog{}
	}

	adminEmail := config.GetAdminEmail(c.Request)
	data := map[string]interface{}{
		"Title":              "Quality Audit & Compliance Shield",
		"AdminEmail":         adminEmail,
		"Page":               "quality",
		"QualityInspections": inspections,
		"MTCCertificates":    mtcs,
		"FlaggedLogs":        flaggedLogs,
	}

	renderAdminView(c, "admin_quality_audit.html", data)
}

// HandleCreateAudit handles POST /admin/audit/create
func HandleCreateAudit(c *gin.Context) {
	log.Println("[DEBUG] [HandleCreateAudit] Processing new quality audit form submission...")

	if err := c.Request.ParseMultipartForm(10 << 20); err != nil {
		log.Printf("[ERROR] [HandleCreateAudit] Failed to parse multipart form: %v", err)
		c.String(http.StatusBadRequest, "Bad Request: Unable to parse form data")
		return
	}

	workPackageID, err := strconv.Atoi(c.PostForm("work_package_id"))
	if err != nil || workPackageID <= 0 {
		log.Printf("[ERROR] [HandleCreateAudit] Invalid or missing work_package_id: %q", c.PostForm("work_package_id"))
		c.String(http.StatusBadRequest, "Invalid Work Package ID")
		return
	}

	supplierID, err := strconv.Atoi(c.PostForm("supplier_id"))
	if err != nil || supplierID <= 0 {
		log.Printf("[ERROR] [HandleCreateAudit] Invalid or missing supplier_id: %q", c.PostForm("supplier_id"))
		c.String(http.StatusBadRequest, "Invalid Supplier ID")
		return
	}

	inspectionType := c.PostForm("inspection_type")
	if inspectionType == "" {
		inspectionType = c.PostForm("inspection_type_select")
	}
	if inspectionType == "" || inspectionType == "custom" {
		inspectionType = "General Quality Inspection"
	}

	reportFilePath := ""
	file, header, err := c.Request.FormFile("audit_report_file")
	if err == nil && header != nil {
		defer file.Close()

		uploadDir := "./storage/reports/"
		if err := os.MkdirAll(uploadDir, os.ModePerm); err == nil {
			dstPath := filepath.Join(uploadDir, fmt.Sprintf("wp_%d_%s", workPackageID, header.Filename))
			dst, createErr := os.Create(dstPath)
			if createErr == nil {
				defer dst.Close()
				if _, copyErr := io.Copy(dst, file); copyErr == nil {
					reportFilePath = dstPath
					log.Printf("[SUCCESS] [HandleCreateAudit] Successfully uploaded audit report to %s", dstPath)
				}
			}
		}
	} else {
		reportFilePath = c.PostForm("report_file_path")
	}

	passedVal := c.PostForm("passed")
	qi := models.QualityInspection{
		WorkPackageID:    workPackageID,
		SupplierID:       supplierID,
		InspectionType:   inspectionType,
		Passed:           passedVal == "1" || passedVal == "true",
		MeasuredValues:   c.PostForm("measured_values"),
		ToleranceAllowed: c.PostForm("tolerance_allowed"),
		ReportFilePath:   reportFilePath,
		Comments:         c.PostForm("comments"),
	}

	newID, err := models.CreateQualityInspection(qi)
	if err != nil {
		log.Printf("[ERROR] [HandleCreateAudit] Failed to save audit: %v", err)
		c.String(http.StatusInternalServerError, "Internal Server Error: Failed to save quality inspection")
		return
	}

	log.Printf("[SUCCESS] [HandleCreateAudit] Successfully saved quality audit ID=%d", newID)
	c.Redirect(http.StatusSeeOther, "/admin/compliance")
}

// GetAddAuditFormHandler handles GET /admin/audit-form/add
func GetAddAuditFormHandler(c *gin.Context) {
	adminEmail := config.GetAdminEmail(c.Request)

	wpResult, _, err := models.GetFilteredWorkPackages("", "", 1, 100)
	if err != nil {
		log.Printf("[ERROR] [GetAddAuditFormHandler] Failed to fetch work packages: %v", err)
	}

	suppliers, err := models.GetAllSuppliers()
	if err != nil {
		log.Printf("[ERROR] [GetAddAuditFormHandler] Failed to fetch suppliers: %v", err)
	}

	data := map[string]interface{}{
		"Title":        "Quality Audit & Compliance Shield Form",
		"AdminEmail":   adminEmail,
		"Page":         "audit form",
		"WorkPackages": wpResult.WorkPackages,
		"Suppliers":    suppliers,
	}

	renderAdminView(c, "admin_quality_audit_form.html", data)
}

// RenderSupplierDetailsPage handles GET /admin/sme/details?id=X
func RenderSupplierDetailsPage(c *gin.Context) {
	supplierID, err := strconv.Atoi(c.Query("id"))
	if err != nil || supplierID <= 0 {
		log.Printf("[WARN] [RenderSupplierDetailsPage] Invalid or missing supplier ID: %s", c.Query("id"))
		c.Redirect(http.StatusSeeOther, "/admin/sme")
		return
	}

	adminEmail := config.GetAdminEmail(c.Request)
	supplierDetails, err := models.SupplierDetailsPage(supplierID)
	if err != nil {
		log.Printf("[ERROR] [RenderSupplierDetailsPage] Failed to fetch supplier details for ID %d: %v", supplierID, err)
		c.Redirect(http.StatusSeeOther, "/admin/sme")
		return
	}

	data := map[string]interface{}{
		"Title":           "Supplier Details",
		"AdminEmail":      adminEmail,
		"SupplierDetails": supplierDetails,
	}

	renderAdminView(c, "admin_supplier_details.html", data)
}

// RenderOnboardingPage renders the SME registration form view via GET
func RenderOnboardingPage(c *gin.Context) {
	data := map[string]interface{}{
		"Title": "SME Manufacturer Onboarding Portal",
	}
	renderAdminView(c, "admin_sme_onboarding.html", data)
}

func parseInt(val string) int {
	res, _ := strconv.Atoi(val)
	return res
}

func getSafeSliceVal(arr []string, index int) string {
	if index < len(arr) {
		return arr[index]
	}
	return ""
}

func HandleOnboardingSubmission(c *gin.Context) {
	w := c.Writer
	r := c.Request

	if err := r.ParseForm(); err != nil {
		log.Printf("[ERROR] [HandleOnboardingSubmission] Failed to parse form: %v", err)
		http.Error(w, "Bad Request: Invalid Form Data", http.StatusBadRequest)
		return
	}

	// 1. Bind to Supplier Model
	supplier := models.Supplier{
		CompanyName:         r.FormValue("company_name"),
		ContactEmail:        r.FormValue("contact_email"),
		City:                r.FormValue("city"),
		State:               r.FormValue("state"),
		Phone:               r.FormValue("phone"),
		GSTNumber:           r.FormValue("gst_number"),
		MSMERegNumber:       r.FormValue("msme_reg_number"),
		ISOStandard:         r.FormValue("iso_standard"),
		PlantAreaSqFt:       parseInt(r.FormValue("plant_area_sq_ft")),
		WorkerCount:         parseInt(r.FormValue("worker_count")),
		CapabilitiesSummary: r.FormValue("capabilities_summary"),
		IsVerified:          false,
		NDASigned:           r.FormValue("nda_signed") == "true",
	}

	// 2. Bind to SupplierCapability Model
	capability := models.SupplierCapability{
		Category:         r.FormValue("category"),
		MachiningType:    r.FormValue("machining_type"),
		MaxTolerance:     r.FormValue("max_tolerance"),
		MaxComponentDim:  r.FormValue("max_component_dim"),
		MaterialsHandled: r.FormValue("materials_handled"),
		CapacityPerMonth: parseInt(r.FormValue("capacity_per_month")),
	}

	// 3. Bind to MachineStatus Slice Models
	names := r.Form["machine_name[]"]
	calibrations := r.Form["last_calibration[]"]
	services := r.Form["next_service_due[]"]
	notes := r.Form["notes[]"]

	var machines []models.MachineStatus
	for i := 0; i < len(names); i++ {
		if names[i] != "" {
			m := models.MachineStatus{
				MachineName:     names[i],
				IsOperational:   true,
				LastCalibration: getSafeSliceVal(calibrations, i),
				NextServiceDue:  getSafeSliceVal(services, i),
				Notes:           getSafeSliceVal(notes, i),
			}
			machines = append(machines, m)
		}
	}

	supplierID, err := models.CreateSupplier(supplier)

	if err != nil {
		log.Printf("[ERROR] [HandleOnboardingSubmission] Failed to create supplier: %v", err)
		data := map[string]interface{}{
			"Title": "SME Manufacturer Onboarding Portal",
			"Error": "Failed to save registration. Please check your inputs and try again.",
		}
		renderAdminView(c, "admin_sme_onboarding.html", data)
		return
	}
	capabilityId, err := models.CreateSupplierCapability(capability)

	if err != nil {
		log.Printf("[ERROR] [HandleOnboardingSubmission] Failed to create supplier capability: %v", err)
		data := map[string]interface{}{
			"Title": "SME Manufacturer Onboarding Portal",
			"Error": "Failed to save registration. Please check your inputs and try again.",
		}
		renderAdminView(c, "admin_sme_onboarding.html", data)
		return
	}
	log.Printf("[INFO] [HandleOnboardingSubmission] Successfully created supplier capability with ID: %d for supplier ID: %d", capabilityId, supplierID)
	for _, machine := range machines {
		machine.SupplierID = int(supplierID)
		machineId, err := models.CreateMachineStatus(machine)
		if err != nil {
			log.Printf("[ERROR] [HandleOnboardingSubmission] Failed to create machine status: %v", err)
			data := map[string]interface{}{
				"Title": "SME Manufacturer Onboarding Portal",
				"Error": "Failed to save registration. Please check your inputs and try again.",
			}
			renderAdminView(c, "admin_sme_onboarding.html", data)
			return
		}
		log.Printf("[INFO] [HandleOnboardingSubmission] Successfully created machine status with ID: %d for supplier ID: %d", machineId, supplierID)
	}

	log.Printf("[SUCCESS] [HandleOnboardingSubmission] Successfully registered supplier ID: %d , ", supplierID)
	http.Redirect(w, r, "/admin/sme?success=true", http.StatusSeeOther)
}

// AdminRFQDetailAndMatchHandler handles POST /admin/rfqs/update-status
func AdminRFQDetailAndMatchHandler(c *gin.Context) {
	w := c.Writer
	r := c.Request

	log.Printf("[INFO] [AdminRFQDetailAndMatchHandler] Incoming request: Method=%s, RemoteAddr=%s, URI=%s", r.Method, r.RemoteAddr, r.RequestURI)

	// Step 1: Authentication / Session Check
	adminEmail := config.GetAdminEmail(r)
	if adminEmail == "" {
		log.Printf("[WARN] [AdminRFQDetailAndMatchHandler] Unauthorized access attempt detected.")
		http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
		return
	}

	// Step 2: Parse Query Parameters for RFQ ID
	rfqIDStr := r.FormValue("rfq_id")
	if rfqIDStr == "" {
		log.Printf("[WARN] [AdminRFQDetailAndMatchHandler] Missing 'id' parameter.")
		http.Error(w, "Bad Request: Missing RFQ ID", http.StatusBadRequest)
		return
	}

	rfqID, err := strconv.Atoi(rfqIDStr)
	if err != nil || rfqID <= 0 {
		log.Printf("[ERROR] [AdminRFQDetailAndMatchHandler] Invalid RFQ ID format: '%s'", rfqIDStr)
		http.Error(w, "Invalid RFQ ID", http.StatusBadRequest)
		return
	}
	log.Printf("[INFO] [AdminRFQDetailAndMatchHandler] Target RFQ ID parsed successfully: %d", rfqID)

	// Step 3: Fetch Target RFQ Record
	rfq, err := models.GetRFQByID(rfqID)
	if err != nil {
		log.Printf("[ERROR] [AdminRFQDetailAndMatchHandler] RFQ record not found for ID %d: %v", rfqID, err)
		http.Error(w, "RFQ Not Found", http.StatusNotFound)
		return
	}
	log.Printf("[SUCCESS] [AdminRFQDetailAndMatchHandler] Fetched RFQ Code: %s, Category: %s, Material: %s, Current Status: %s",
		rfq.RFQCode, rfq.Category, rfq.Material, rfq.Status)

	// Step 4: Existing Capable SME Filter (Untouched as requested)
	capableSuppliers, err := models.GetCapableSuppliersForRFQ(rfq.Category, rfq.Material)
	if err != nil {
		log.Printf("[ERROR] [AdminRFQDetailAndMatchHandler] Failed to query capable suppliers: %v", err)
		capableSuppliers = []models.Supplier{}
	}

	// Step 5: Compute Cosine Similarity between RFQ Requirements and SME Capabilities Summary
	allSuppliers, err := models.GetAllVerifiedSuppliers()
	if err != nil {
		log.Printf("[WARN] [AdminRFQDetailAndMatchHandler] Fallback to capableSuppliers for similarity scoring: %v", err)
		allSuppliers = capableSuppliers
	}

	// Combine RFQ requirements with category & material for richer semantic matching
	rfqQueryText := rfq.Requirements + " " + rfq.Category + " " + rfq.Material

	var scoredSMEs []models.SupplierMatchDTO
	for _, sup := range allSuppliers {
		score := utility.ComputeCosineSimilarity(rfqQueryText, sup.CapabilitiesSummary)
		scoredSMEs = append(scoredSMEs, models.SupplierMatchDTO{
			Supplier:             sup,
			SimilarityScore:      score,
			SimilarityPercentage: int(math.Round(score * 100)),
		})
	}

	// Sort by highest similarity score first (tie-breaker: supplier rating)
	sort.Slice(scoredSMEs, func(i, j int) bool {
		if scoredSMEs[i].SimilarityScore == scoredSMEs[j].SimilarityScore {
			return scoredSMEs[i].Rating > scoredSMEs[j].Rating
		}
		return scoredSMEs[i].SimilarityScore > scoredSMEs[j].SimilarityScore
	})

	// Limit to Top 10 SMEs
	if len(scoredSMEs) > 10 {
		scoredSMEs = scoredSMEs[:10]
	}
	if rfq.DrawingFilePath != "" {
		rfq.DrawingFiles = strings.Split(rfq.DrawingFilePath, ",")
	}
	log.Printf("[SUCCESS] [AdminRFQDetailAndMatchHandler] Ranked top %d SMEs using Cosine Similarity.", len(scoredSMEs))

	// Step 6: Construct View Data Context
	data := map[string]interface{}{
		"Title":            "RFQ Review & SME Matching Desk",
		"AdminEmail":       adminEmail,
		"Page":             "rfq_detail",
		"RFQ":              rfq,
		"CapableSuppliers": scoredSMEs,
	}

	// Step 7: Render View
	log.Printf("[INFO] [AdminRFQDetailAndMatchHandler] Rendering template 'admin_rfq_detail.html'...")
	renderAdminView(c, "admin_rfq_detail.html", data)
	log.Printf("[SUCCESS] [AdminRFQDetailAndMatchHandler] Request completed successfully for RFQ ID=%d", rfqID)
}

// AdminRFQDetailAndMatchScreenshotHandler handles GET /admin/rfqs/screenshot/:id
func AdminRFQDetailAndMatchScreenshotHandler(c *gin.Context) {
	w := c.Writer
	r := c.Request

	start := time.Now()
	log.Printf("[INFO] [AdminRFQDetailAndMatchScreenshotHandler] Incoming request: Method=%s, RemoteAddr=%s, URI=%s", r.Method, r.RemoteAddr, r.RequestURI)

	if r.Method != http.MethodGet {
		log.Printf("[WARN] [AdminRFQDetailAndMatchScreenshotHandler] Method not allowed: Method=%s, URI=%s", r.Method, r.RequestURI)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	adminEmail := config.GetAdminEmail(r)
	if adminEmail == "" {
		log.Printf("[WARN] [AdminRFQDetailAndMatchScreenshotHandler] Unauthorized access attempt from RemoteAddr=%s, URI=%s", r.RemoteAddr, r.RequestURI)
		http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
		return
	}
	log.Printf("[DEBUG] [AdminRFQDetailAndMatchScreenshotHandler] Authenticated admin=%q", adminEmail)

	rfqIDStr := c.Param("id")
	if rfqIDStr == "" {
		log.Printf("[WARN] [AdminRFQDetailAndMatchScreenshotHandler] Missing 'id' path parameter for URI=%s", r.RequestURI)
		http.Error(w, "Bad Request: Missing RFQ ID", http.StatusBadRequest)
		return
	}

	rfqID, err := strconv.Atoi(rfqIDStr)
	if err != nil || rfqID <= 0 {
		log.Printf("[ERROR] [AdminRFQDetailAndMatchScreenshotHandler] Invalid RFQ ID: raw=%q, err=%v", rfqIDStr, err)
		http.Error(w, "Invalid RFQ ID", http.StatusBadRequest)
		return
	}
	log.Printf("[DEBUG] [AdminRFQDetailAndMatchScreenshotHandler] Parsed valid rfq_id=%d", rfqID)

	// 1. Fetch RFQ
	rfq, err := models.GetRFQByID(rfqID)
	if err != nil {
		log.Printf("[ERROR] [AdminRFQDetailAndMatchScreenshotHandler] RFQ ID=%d not found or query failed: %v", rfqID, err)
		http.Error(w, "RFQ Not Found", http.StatusNotFound)
		return
	}
	log.Printf("[DEBUG] [AdminRFQDetailAndMatchScreenshotHandler] Loaded RFQ ID=%d code=%q company=%q category=%q material=%q",
		rfqID, rfq.RFQCode, rfq.CompanyName, rfq.Category, rfq.Material)

	// 2. Compute Cosine Similarity for Top 10 SME Matches
	allSuppliers, err := models.GetAllVerifiedSuppliers()
	if err != nil {
		log.Printf("[WARN] [AdminRFQDetailAndMatchScreenshotHandler] GetAllVerifiedSuppliers failed for RFQ ID=%d: %v (defaulting to empty slice)", rfqID, err)
		allSuppliers = []models.Supplier{}
	} else {
		log.Printf("[DEBUG] [AdminRFQDetailAndMatchScreenshotHandler] Fetched %d verified suppliers for similarity scoring (RFQ ID=%d)", len(allSuppliers), rfqID)
	}

	rfqQueryText := rfq.Requirements + " " + rfq.Category + " " + rfq.Material
	log.Printf("[DEBUG] [AdminRFQDetailAndMatchScreenshotHandler] Similarity query text for RFQ ID=%d: len=%d", rfqID, len(rfqQueryText))

	var scoredSMEs []models.SupplierMatchDTO
	for _, sup := range allSuppliers {
		score := utility.ComputeCosineSimilarity(rfqQueryText, sup.CapabilitiesSummary)
		pct := int(math.Round(score * 100))
		scoredSMEs = append(scoredSMEs, models.SupplierMatchDTO{
			Supplier:             sup,
			SimilarityScore:      score,
			SimilarityPercentage: pct,
		})
	}

	sort.Slice(scoredSMEs, func(i, j int) bool {
		if scoredSMEs[i].SimilarityScore == scoredSMEs[j].SimilarityScore {
			return scoredSMEs[i].Rating > scoredSMEs[j].Rating
		}
		return scoredSMEs[i].SimilarityScore > scoredSMEs[j].SimilarityScore
	})

	totalScored := len(scoredSMEs)
	if len(scoredSMEs) > 10 {
		scoredSMEs = scoredSMEs[:10]
	}
	log.Printf("[DEBUG] [AdminRFQDetailAndMatchScreenshotHandler] Cosine similarity complete for RFQ ID=%d: total_scored=%d, top_selected=%d",
		rfqID, totalScored, len(scoredSMEs))

	// 3. Fetch Assigned SMEs, Converted Work Packages, Payment History & Audit Logs
	assignedSMEs, err := models.GetAssignedSMEsForRFQ(rfqID)
	if err != nil {
		log.Printf("[WARN] [AdminRFQDetailAndMatchScreenshotHandler] GetAssignedSMEsForRFQ failed for RFQ ID=%d: %v", rfqID, err)
	} else {
		log.Printf("[DEBUG] [AdminRFQDetailAndMatchScreenshotHandler] Fetched %d assigned SMEs for RFQ ID=%d", len(assignedSMEs), rfqID)
	}

	workPackages, err := models.GetWorkPackagesByRFQID(rfqID)
	if err != nil {
		log.Printf("[WARN] [AdminRFQDetailAndMatchScreenshotHandler] GetWorkPackagesByRFQID failed for RFQ ID=%d: %v", rfqID, err)
	} else {
		log.Printf("[DEBUG] [AdminRFQDetailAndMatchScreenshotHandler] Fetched %d work packages for RFQ ID=%d", len(workPackages), rfqID)
	}

	payments, err := models.GetPaymentsForRFQ(rfqID)
	if err != nil {
		log.Printf("[WARN] [AdminRFQDetailAndMatchScreenshotHandler] GetPaymentsForRFQ failed for RFQ ID=%d: %v", rfqID, err)
	} else {
		log.Printf("[DEBUG] [AdminRFQDetailAndMatchScreenshotHandler] Fetched %d payment records for RFQ ID=%d", len(payments), rfqID)
	}

	auditLogs, err := models.GetAuditLogsForRFQ(rfqID)
	if err != nil {
		log.Printf("[WARN] [AdminRFQDetailAndMatchScreenshotHandler] GetAuditLogsForRFQ failed for RFQ ID=%d: %v", rfqID, err)
	} else {
		log.Printf("[DEBUG] [AdminRFQDetailAndMatchScreenshotHandler] Fetched %d audit logs for RFQ ID=%d", len(auditLogs), rfqID)
	}

	// 4. Construct Comprehensive Context
	detailsData := models.RFQComprehensiveDetails{
		RFQ:              rfq,
		MatchedSuppliers: scoredSMEs,
		AssignedSMEs:     assignedSMEs,
		WorkPackages:     workPackages,
		PaymentTrackers:  payments,
		AuditLogs:        auditLogs,
	}

	data := map[string]interface{}{
		"Title":      "RFQ Review & Comprehensive Audit Desk",
		"AdminEmail": adminEmail,
		"Page":       "rfq_detail",
		"RFQ":        rfq,
		"Details":    detailsData,
	}

	log.Printf("[DEBUG] [AdminRFQDetailAndMatchScreenshotHandler] Rendering template 'admin_rfq_screenshot_details.html' for RFQ ID=%d", rfqID)
	renderAdminView(c, "admin_rfq_screenshot_details.html", data)
	log.Printf("[SUCCESS] [AdminRFQDetailAndMatchScreenshotHandler] Completed request for RFQ ID=%d (elapsed=%v)", rfqID, time.Since(start))
}

func HandleGetWorkPackageSuppliers(c *gin.Context) {
	w := c.Writer
	r := c.Request

	if r.Method != http.MethodGet {
		log.Printf("[WARN] [HandleGetWorkPackageSuppliers] Invalid HTTP method: %s from %s", r.Method, r.RemoteAddr)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := c.Param("id")
	if idStr == "" {
		log.Printf("[WARN] [HandleGetWorkPackageSuppliers] Missing work package ID in request path from %s", r.RemoteAddr)
		http.Error(w, "Missing work package ID", http.StatusBadRequest)
		return
	}

	log.Printf("[INFO] [HandleGetWorkPackageSuppliers] Fetching assigned suppliers for WorkPackageID=%s", idStr)

	suppliers, err := models.GetWorkPackageSuppliers(idStr)
	if err != nil {
		// Return 400 Bad Request if the ID failed integer parsing, otherwise 500 Internal Server Error
		if strings.Contains(err.Error(), "invalid work package ID") {
			log.Printf("[WARN] [HandleGetWorkPackageSuppliers] Bad request for WorkPackageID=%s: %v", idStr, err)
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		log.Printf("[ERROR] [HandleGetWorkPackageSuppliers] Database error fetching suppliers for WorkPackageID=%s: %v", idStr, err)
		http.Error(w, "Database error querying suppliers", http.StatusInternalServerError)
		return
	}

	// Ensure non-nil slice so empty results encode as [] instead of null
	if suppliers == nil {
		suppliers = []models.SupplierResponse{}
	}

	log.Printf("[INFO] [HandleGetWorkPackageSuppliers] Successfully retrieved %d supplier(s) for WorkPackageID=%s", len(suppliers), idStr)

	// Return JSON matching frontend expectations
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]any{
		"suppliers": suppliers,
	}); err != nil {
		log.Printf("[ERROR] [HandleGetWorkPackageSuppliers] Failed to encode JSON response for WorkPackageID=%s: %v", idStr, err)
		http.Error(w, "Failed to encode JSON response", http.StatusInternalServerError)
	}
}

func HandleUpdateSupplierStatus(c *gin.Context) {
	w := c.Writer
	r := c.Request

	log.Printf("[DEBUG] [HandleUpdateSupplierStatus] Incoming request: Method=%s Path=%s RemoteAddr=%s", r.Method, r.URL.Path, r.RemoteAddr)

	filter := "all"

	if r.Method != http.MethodGet {
		log.Printf("[WARN] [HandleUpdateSupplierStatus] Invalid HTTP method: %s from %s", r.Method, r.RemoteAddr)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := c.Param("id")
	statusStr := c.Param("status")
	log.Printf("[DEBUG] [HandleUpdateSupplierStatus] Extracted PathValues: id=%q, status=%q", idStr, statusStr)

	if idStr == "" || statusStr == "" {
		log.Printf("[WARN] [HandleUpdateSupplierStatus] Missing id or status path parameter from %s", r.RemoteAddr)
		http.Error(w, "Missing supplier ID or status", http.StatusBadRequest)
		return
	}

	log.Printf("[INFO] [HandleUpdateSupplierStatus] Calling models.UpdateSupplierStatus(id=%s, status=%s)", idStr, statusStr)
	err := models.UpdateSupplierStatus(idStr, statusStr)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Printf("[WARN] [HandleUpdateSupplierStatus] SupplierID=%s not found in DB", idStr)
			http.Error(w, "Supplier not found", http.StatusNotFound)
			return
		}
		if strings.Contains(err.Error(), "invalid supplier") {
			log.Printf("[WARN] [HandleUpdateSupplierStatus] Validation failed for SupplierID=%s: %v", idStr, err)
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		log.Printf("[ERROR] [HandleUpdateSupplierStatus] Database error updating SupplierID=%s: %v", idStr, err)
		http.Error(w, "Failed to update supplier status", http.StatusInternalServerError)
		return
	}

	log.Printf("[SUCCESS] [HandleUpdateSupplierStatus] Successfully updated SupplierID=%s to Status=%s", idStr, statusStr)

	search := ""
	log.Printf("[DEBUG] [HandleUpdateSupplierStatus] Fetching refreshed paginated suppliers: filter=%q, search=%q, page=1, limit=10", filter, search)

	// Fetch Paginated & Filtered Data
	paginatedData, err := models.GetPaginatedSuppliers(filter, search, 1, 10)
	if err != nil {
		log.Printf("[ERROR] [HandleUpdateSupplierStatus] Failed to load paginated suppliers: %v", err)
		paginatedData = models.PaginatedResult{
			Suppliers:   []models.Supplier{},
			TotalPages:  1,
			CurrentPage: 1,
			Filter:      filter,
			Search:      search,
		}
	} else {
		log.Printf("[DEBUG] [HandleUpdateSupplierStatus] Retrieved %d suppliers (CurrentPage=%d, TotalPages=%d)", len(paginatedData.Suppliers), paginatedData.CurrentPage, paginatedData.TotalPages)
	}

	// Construct View Data Context
	data := map[string]interface{}{
		"Title":      "SME Supplier Directory",
		"Page":       "sme",
		"Suppliers":  paginatedData.Suppliers,
		"Pagination": paginatedData,
		"Filter":     filter,
		"Search":     search,
	}

	log.Printf("[DEBUG] [HandleUpdateSupplierStatus] Rendering template 'admin_sme.html' for SupplierID=%s", idStr)
	renderAdminView(c, "admin_sme.html", data)
	log.Printf("[DEBUG] [HandleUpdateSupplierStatus] Completed request for SupplierID=%s", idStr)
}

func RenderDetails(c *gin.Context) {
	r := c.Request
	adminEmail := config.GetAdminEmail(r)

	data := map[string]interface{}{
		"Title":      "Work Package General Overview",
		"AdminEmail": adminEmail,
	}

	log.Printf("[INFO] [RenderDetails] Rendering general work package details view")
	renderAdminView(c, "admin_work_package_general.html", data)
}

func RenderWorkPackageDetailsPage(c *gin.Context) {
	w := c.Writer
	r := c.Request

	// Extract ID from URL path (splits `/admin/work-packages/203` by '/')
	pathParts := strings.Split(strings.TrimSpace(r.URL.Path), "/")
	if len(pathParts) == 0 {
		log.Printf("[WARN] [RenderWorkPackageDetailsPage] Invalid URL path structure: %s", r.URL.Path)
		http.Redirect(w, r, "/admin/work/packages", http.StatusSeeOther)
		return
	}

	idStr := pathParts[len(pathParts)-1]
	wpID, err := strconv.Atoi(idStr)
	if err != nil || wpID <= 0 {
		log.Printf("[WARN] [RenderWorkPackageDetailsPage] Invalid work package ID format: %s", idStr)
		http.Redirect(w, r, "/admin/work/packages", http.StatusSeeOther)
		return
	}

	adminEmail := config.GetAdminEmail(r)

	// Query database model for work package details and joined supplier info
	wpDetails, err := models.GetWorkPackageDetailsByID(wpID)
	if err != nil {
		log.Printf("[ERROR] [RenderWorkPackageDetailsPage] Work package not found for ID %d: %v", wpID, err)
		http.Redirect(w, r, "/admin/work/packages", http.StatusSeeOther)
		return
	}

	log.Printf("[INFO] [RenderWorkPackageDetailsPage] Successfully loaded inspection view for Work Package ID: %d", wpID)

	data := map[string]interface{}{
		"Title":      "Work Package #" + strconv.Itoa(wpID) + " - Audit & Inspection",
		"AdminEmail": adminEmail,
		"Package":    wpDetails,
	}

	renderAdminView(c, "admin_work_package_details.html", data)
}

func ViewAllPreviousAudits(c *gin.Context) {
	w := c.Writer
	r := c.Request

	if r.Method != http.MethodGet {
		log.Printf("[WARN] [ViewAllPreviousAudits] Invalid HTTP method: %s", r.Method)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	log.Printf("[DEBUG] [ViewAllPreviousAudits] API Request received from IP: %s | Method: %s", r.RemoteAddr, r.Method)

	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		log.Printf("[ERROR] Invalid or missing ID path parameter %q: %v", idStr, err)
		http.Error(w, "Invalid ID parameter", http.StatusBadRequest)
		return
	}

	// 1. Fetch all previous quality audits / inspections via Model DAO
	audits, err := models.GetAllQualityInspectionsByWorkPackage(id)
	if err != nil {
		log.Printf("[ERROR] [ViewAllPreviousAudits] Failed to retrieve quality inspection audits: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   "Internal Server Error: Unable to fetch previous audits",
		})
		return
	}

	log.Printf("[INFO] [ViewAllPreviousAudits] Retrieved %d inspection audit records successfully", len(audits))

	// 2. Prepare JSON Response Payload
	responsePayload := map[string]interface{}{
		"success":             true,
		"title":               "Previous Quality Audits & Payout Shield | Kuberain Industry",
		"quality_inspections": audits,
	}

	// 3. Set Content-Type header to application/json and write status OK
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// 4. Encode and send JSON response
	if err := json.NewEncoder(w).Encode(responsePayload); err != nil {
		log.Printf("[ERROR] [ViewAllPreviousAudits] Failed to encode JSON response: %v", err)
		return
	}

	log.Printf("[SUCCESS] [ViewAllPreviousAudits] Successfully processed and returned JSON audit history response")
}

// 2. GET /admin/suppliers/matching?category=...
func GetMatchingSuppliers(c *gin.Context) {
	w := c.Writer
	r := c.Request

	category := strings.TrimSpace(r.URL.Query().Get("category"))

	suppliers, err := models.GetMatchingSuppliers(category)
	if err != nil {
		log.Printf("[ERROR] [GetMatchingSuppliersAPI] Failed: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": "Failed to fetch suppliers"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(suppliers)
}

// DownloadUploadedFilePOST securely handles file downloads from the static directory.
func DownloadUploadedFilePOST(c *gin.Context) {
	w := c.Writer
	r := c.Request

	log.Printf("[INFO] [DownloadUploadedFilePOST] Incoming request: Method=%s, RemoteAddr=%s, URI=%s", r.Method, r.RemoteAddr, r.RequestURI)

	if r.Method != http.MethodPost {
		log.Printf("[WARN] [DownloadUploadedFilePOST] Invalid HTTP method: %s", r.Method)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	var requestedPath string
	contentType := r.Header.Get("Content-Type")
	log.Printf("[DEBUG] [DownloadUploadedFilePOST] Content-Type header: '%s'", contentType)

	if strings.Contains(contentType, "application/json") {
		var req models.DownloadRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			log.Printf("[ERROR] [DownloadUploadedFilePOST] JSON decode error: %v", err)
			http.Error(w, "Bad Request: Invalid JSON", http.StatusBadRequest)
			return
		}
		requestedPath = req.FilePath
		log.Printf("[DEBUG] [DownloadUploadedFilePOST] Extracted JSON file_path: '%s'", requestedPath)
	} else {
		requestedPath = r.FormValue("file_path")
		log.Printf("[DEBUG] [DownloadUploadedFilePOST] Extracted Form file_path: '%s'", requestedPath)
	}

	requestedPath = strings.TrimSpace(requestedPath)
	if requestedPath == "" {
		log.Printf("[WARN] [DownloadUploadedFilePOST] Empty file_path received after trimming.")
		http.Error(w, "Bad Request: file_path is required", http.StatusBadRequest)
		return
	}

	// Clean all leading slashes and whitespace robustly (handles single or double slashes like '//static/...')
	cleanInput := strings.TrimLeft(requestedPath, "/")
	log.Printf("[DEBUG] [DownloadUploadedFilePOST] Cleaned input path: '%s'", cleanInput)

	// Automatically map paths whether they include "static/" or start directly with "uploads/" / "drawings/"
	var targetPath string
	if strings.HasPrefix(cleanInput, "static/") {
		targetPath = filepath.Clean(cleanInput)
		log.Printf("[DEBUG] [DownloadUploadedFilePOST] Matched 'static/' prefix -> targetPath: '%s'", targetPath)
	} else {
		// Fallback: prepend static/ if it doesn't already start with it
		targetPath = filepath.Clean(filepath.Join("static", cleanInput))
		log.Printf("[DEBUG] [DownloadUploadedFilePOST] Prepend static fallback -> targetPath: '%s'", targetPath)
	}

	// Absolute path security check to prevent directory traversal (e.g., ../../etc/passwd)
	absStatic, err := filepath.Abs("static")
	if err != nil {
		log.Printf("[ERROR] [DownloadUploadedFilePOST] Failed to resolve absolute path for 'static': %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	absTarget, err := filepath.Abs(targetPath)
	if err != nil {
		log.Printf("[ERROR] [DownloadUploadedFilePOST] Failed to resolve absolute path for target '%s': %v", targetPath, err)
		http.Error(w, "Bad Request: Invalid path", http.StatusBadRequest)
		return
	}

	log.Printf("[DEBUG] [DownloadUploadedFilePOST] Security check paths -> absStatic: '%s' | absTarget: '%s'", absStatic, absTarget)

	// Strictly verify that the target file resides inside the absolute "static" directory path
	if !strings.HasPrefix(absTarget, absStatic) {
		log.Printf("[WARN] [DownloadUploadedFilePOST] Blocked path traversal attempt! Requested: '%s' | Resolved: '%s' | Allowed Base: '%s'", requestedPath, absTarget, absStatic)
		http.Error(w, "Forbidden: Access denied outside static directory", http.StatusForbidden)
		return
	}

	// Verify file existence on disk
	info, err := os.Stat(absTarget)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf("[WARN] [DownloadUploadedFilePOST] File does not exist on disk: '%s'", absTarget)
			http.Error(w, "Not Found: File does not exist", http.StatusNotFound)
			return
		}
		log.Printf("[ERROR] [DownloadUploadedFilePOST] os.Stat error for '%s': %v", absTarget, err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	if info.IsDir() {
		log.Printf("[WARN] [DownloadUploadedFilePOST] Target path is a directory, not a file: '%s'", absTarget)
		http.Error(w, "Bad Request: Target is a directory", http.StatusBadRequest)
		return
	}

	log.Printf("[DEBUG] [DownloadUploadedFilePOST] File verified on disk -> Size: %d bytes, ModTime: %v", info.Size(), info.ModTime())

	// Force browser file download preserving original filename and spaces
	fileName := filepath.Base(absTarget)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, fileName))
	w.Header().Set("Content-Type", "application/octet-stream")

	log.Printf("[SUCCESS] [DownloadUploadedFilePOST] Streaming file '%s' as '%s' (%d bytes)...", absTarget, fileName, info.Size())
	http.ServeFile(w, r, absTarget)
}

func RenderDispatchPerProjectPage(c *gin.Context) {
	w := c.Writer
	r := c.Request

	parts := strings.Split(strings.TrimSpace(r.URL.Path), "/")
	if len(parts) == 0 {
		http.Redirect(w, r, "/admin/work/packages", http.StatusSeeOther)
		return
	}

	idStr := parts[len(parts)-1]
	wpID, err := strconv.Atoi(idStr)
	if err != nil || wpID <= 0 {
		log.Printf("[WARN] [RenderDispatchPage] Invalid dispatch work package ID: %s", idStr)
		http.Redirect(w, r, "/admin/work/packages", http.StatusSeeOther)
		return
	}

	dispatchData, err := models.GetDispatchDetailsByID(wpID)
	if err != nil {
		log.Printf("[ERROR] [RenderDispatchPage] Dispatch record not found for ID %d", wpID)
		http.Redirect(w, r, "/admin/work/packages", http.StatusSeeOther)
		return
	}

	data := map[string]interface{}{
		"Title":    "Dispatch & Bidding Portal - WP #" + strconv.Itoa(wpID),
		"Dispatch": dispatchData,
	}

	renderAdminView(c, "admin_dispatch_details.html", data)
}

func AddWorkPackageSuppliers(c *gin.Context) {
	w := c.Writer
	r := c.Request

	start := time.Now()
	log.Printf("[DEBUG] [AddWorkPackageSuppliers] Incoming request: method=%s path=%s content_type=%q remote=%s",
		r.Method, r.URL.Path, r.Header.Get("Content-Type"), r.RemoteAddr)

	wpIDStr := c.Param("id")
	log.Printf("[DEBUG] [AddWorkPackageSuppliers] Param id=%q", wpIDStr)

	if wpIDStr == "" {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) >= 4 && parts[2] == "work-packages" {
			wpIDStr = parts[3]
			log.Printf("[DEBUG] [AddWorkPackageSuppliers] Fallback parsed wpIDStr=%q from URL parts=%v", wpIDStr, parts)
		}
	}

	var payload models.AssignSupplierPayload
	if strings.Contains(r.Header.Get("Content-Type"), "application/json") {
		log.Printf("[DEBUG] [AddWorkPackageSuppliers] Decoding JSON request body")
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			log.Printf("[WARN] [AddWorkPackageSuppliers] JSON decode failed: %v (elapsed=%v)", err, time.Since(start))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]any{"success": false, "message": "Invalid JSON"})
			return
		}
		log.Printf("[DEBUG] [AddWorkPackageSuppliers] Decoded JSON payload: %+v", payload)
	} else {
		log.Printf("[DEBUG] [AddWorkPackageSuppliers] Parsing form data")
		if err := r.ParseForm(); err != nil {
			log.Printf("[WARN] [AddWorkPackageSuppliers] ParseForm warning: %v", err)
		}
		if wpIDStr == "" {
			wpIDStr = r.FormValue("work_package_id")
		}
		supIDStr := strings.TrimSpace(r.FormValue("supplier_id"))
		log.Printf("[DEBUG] [AddWorkPackageSuppliers] Form values: wpIDStr=%q supplier_id=%q allocation_notes=%q",
			wpIDStr, supIDStr, r.FormValue("allocation_notes"))

		supID, err := strconv.Atoi(supIDStr)
		if err != nil {
			log.Printf("[WARN] [AddWorkPackageSuppliers] Invalid supplier_id=%q: %v (elapsed=%v)", supIDStr, err, time.Since(start))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]any{"success": false, "message": "Invalid JSON"})
			return
		}
		payload.SupplierID = supID
		payload.AllocationNotes = strings.TrimSpace(r.FormValue("allocation_notes"))
	}

	if payload.WorkPackageID == 0 && wpIDStr != "" {
		wpID, err := strconv.Atoi(strings.TrimSpace(wpIDStr))
		if err != nil {
			log.Printf("[WARN] [AddWorkPackageSuppliers] Invalid wpIDStr=%q: %v (elapsed=%v)", wpIDStr, err, time.Since(start))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]any{"success": false, "message": "Invalid JSON"})
			return
		}
		payload.WorkPackageID = wpID
		log.Printf("[DEBUG] [AddWorkPackageSuppliers] Resolved WorkPackageID=%d from path/form", payload.WorkPackageID)
	}

	if payload.WorkPackageID <= 0 || payload.SupplierID <= 0 {
		log.Printf("[WARN] [AddWorkPackageSuppliers] Validation failed: work_package_id=%d supplier_id=%d (elapsed=%v)",
			payload.WorkPackageID, payload.SupplierID, time.Since(start))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]any{"success": false, "message": "work_package_id and supplier_id are required"})
		return
	}

	log.Printf("[DEBUG] [AddWorkPackageSuppliers] Calling models.AssignSupplierToWorkPackage: wp_id=%d supplier_id=%d notes=%q",
		payload.WorkPackageID, payload.SupplierID, payload.AllocationNotes)

	id, err := models.AssignSupplierToWorkPackage(payload)
	if err != nil {
		if errors.Is(err, utility.ErrSupplierAlreadyAssigned) {
			log.Printf("[WARN] [AddWorkPackageSuppliers] Duplicate assignment rejected: wp_id=%d supplier_id=%d err=%v (elapsed=%v)",
				payload.WorkPackageID, payload.SupplierID, err, time.Since(start))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusConflict)
			_ = json.NewEncoder(w).Encode(map[string]any{"success": false, "message": err.Error()})
			return
		}
		log.Printf("[ERROR] [AddWorkPackageSuppliers] AssignSupplierToWorkPackage failed for wp_id=%d supplier_id=%d: %v (elapsed=%v)",
			payload.WorkPackageID, payload.SupplierID, err, time.Since(start))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]any{"success": false, "message": "Failed to assign supplier"})
		return
	}

	log.Printf("[SUCCESS] [AddWorkPackageSuppliers] Assigned supplier_id=%d to wp_id=%d (assignment_id=%d, elapsed=%v)",
		payload.SupplierID, payload.WorkPackageID, id, time.Since(start))

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(
		map[string]any{
			"success":       true,
			"message":       "Supplier assigned successfully",
			"assignment_id": id,
		})
}
