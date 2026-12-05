/*
====================================================================================================
🏢 ORGANIZATION  : KUBERAIN INDUSTRY
👨‍💻 DEVELOPER     : Rishikesh Patil
📅 DATE          : November 1, 2026
📁 FILE NAME     : supplier.go
📦 PACKAGE       : models
📝 FILE OVERVIEW : Core Data Access Object (DAO) layer managing supplier/SME vendor profiles, database
                   queries, atomic transactions, verification workflows, and capability matching.
====================================================================================================
*/

package models

import (
	"database/sql"
	"fmt"
	"go-mvc-app/constants"
	"go-mvc-app/database"
	"go-mvc-app/utility"

	"log"
	"strconv"
	"strings"
	"time"
)

/*
╔══════════════════════════════════════════════════════════════════════════════════════════════════╗
║ 🛠️ FUNCTION       : CreateSupplier                                                               ║
║ 👨‍💻 DEVELOPER      : Rishikesh Patil (KUBERAIN INDUSTRY)                                          ║
║ 🎯 WHAT IT DOES   : Inserts a single supplier record into the primary `suppliers` table.           ║
║ 🏛️ ARCHITECTURE   : Lightweight single-table persistence mechanism used when basic vendor stubs  ║
║                     are created independently of complex machinery or capability parameters.     ║
╚══════════════════════════════════════════════════════════════════════════════════════════════════╝
*/
func CreateSupplier(s Supplier) (int64, error) {
	query := `INSERT INTO suppliers (company_name, city, state, contact_email, phone, gst_number, msme_reg_number, is_verified, iso_standard, plant_area_sq_ft, worker_count, rating, capabilities_summary, nda_signed) 
              VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	res, err := database.DB.Exec(query, s.CompanyName, s.City, s.State, s.ContactEmail, s.Phone, s.GSTNumber, s.MSMERegNumber, s.IsVerified, s.ISOStandard, s.PlantAreaSqFt, s.WorkerCount, s.Rating, s.CapabilitiesSummary, s.NDASigned)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

/*
╔══════════════════════════════════════════════════════════════════════════════════════════════════╗
║ 🛠️ FUNCTION       : GetSupplierByID                                                              ║
║ 👨‍💻 DEVELOPER      : Rishikesh Patil (KUBERAIN INDUSTRY)                                          ║
║ 🎯 WHAT IT DOES   : Fetches a single supplier profile record by its primary key ID.              ║
║ 🏛️ ARCHITECTURE   : Focuses entirely on single-record point lookups using COALESCE wrappers for  ║
║                     null-safety, bypassing list iteration or filtering overhead.                 ║
╚══════════════════════════════════════════════════════════════════════════════════════════════════╝
*/
func GetSupplierByID(id int) (*Supplier, error) {
	query := `SELECT id, company_name, city, state, contact_email, COALESCE(phone, ''), COALESCE(gst_number, ''), COALESCE(msme_reg_number, ''), is_verified, COALESCE(iso_standard, ''), plant_area_sq_ft, worker_count, rating, COALESCE(capabilities_summary, ''), nda_signed, created_at 
              FROM suppliers WHERE id = ?`
	var s Supplier
	err := database.DB.QueryRow(query, id).Scan(&s.ID, &s.CompanyName, &s.City, &s.State, &s.ContactEmail, &s.Phone, &s.GSTNumber, &s.MSMERegNumber, &s.IsVerified, &s.ISOStandard, &s.PlantAreaSqFt, &s.WorkerCount, &s.Rating, &s.CapabilitiesSummary, &s.NDASigned, &s.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

/*
╔══════════════════════════════════════════════════════════════════════════════════════════════════╗
║ 🛠️ FUNCTION       : VerifySupplier                                                               ║
║ 👨‍💻 DEVELOPER      : Rishikesh Patil (KUBERAIN INDUSTRY)                                          ║
║ 🎯 WHAT IT DOES   : Grants official verification to a supplier (sets is_verified = 1).           ║
║ 🏛️ ARCHITECTURE   : Executes a targeted SQL update statement for rapid administrative status     ║
║                     override without reloading full entity payloads.                             ║
╚══════════════════════════════════════════════════════════════════════════════════════════════════╝
*/
func VerifySupplier(supplierID int) error {
	_, err := database.DB.Exec(`UPDATE suppliers SET is_verified = 1 WHERE id = ?`, supplierID)
	return err
}

/*
╔══════════════════════════════════════════════════════════════════════════════════════════════════╗
║ 🛠️ FUNCTION       : DeleteSupplier                                                               ║
║ 👨‍💻 DEVELOPER      : Rishikesh Patil (KUBERAIN INDUSTRY)                                          ║
║ 🎯 WHAT IT DOES   : Permanently removes a supplier profile entry from the database.              ║
║ 🏛️ ARCHITECTURE   : Direct hard-deletion execution by primary key ID, contrasting with soft      ║
║                     status update wrappers.                                                      ║
╚══════════════════════════════════════════════════════════════════════════════════════════════════╝
*/
func DeleteSupplier(supplierID int) error {
	_, err := database.DB.Exec(`DELETE FROM suppliers WHERE id = ?`, supplierID)
	return err
}

/*
╔══════════════════════════════════════════════════════════════════════════════════════════════════╗
║ 🛠️ FUNCTION       : GetSMESuppliers                                                              ║
║ 👨‍💻 DEVELOPER      : Rishikesh Patil (KUBERAIN INDUSTRY)                                          ║
║ 🎯 WHAT IT DOES   : Retrieves legacy/secondary MSME vendor listings from the sme_suppliers table.║
║ 🏛️ ARCHITECTURE   : Isolates secondary MSME records from the primary unified supplier directory  ║
║                     to maintain complete backward compatibility with distinct table structures.  ║
╚══════════════════════════════════════════════════════════════════════════════════════════════════╝
*/
func GetSMESuppliers() ([]Supplier, error) {
	query := `SELECT id, company_name, city, state, contact_email, phone, gst_number, msme_reg_number, is_verified, iso_standard, plant_area_sq_ft, worker_count, rating, capabilities_summary, nda_signed, created_at 
              FROM sme_suppliers ORDER BY id DESC`

	rows, err := database.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var suppliers []Supplier
	for rows.Next() {
		var s Supplier
		err := rows.Scan(
			&s.ID,
			&s.CompanyName,
			&s.City,
			&s.State,
			&s.ContactEmail,
			&s.Phone,
			&s.GSTNumber,
			&s.MSMERegNumber,
			&s.IsVerified,
			&s.ISOStandard,
			&s.PlantAreaSqFt,
			&s.WorkerCount,
			&s.Rating,
			&s.CapabilitiesSummary,
			&s.NDASigned,
			&s.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		suppliers = append(suppliers, s)
	}

	return suppliers, nil
}

/*
╔══════════════════════════════════════════════════════════════════════════════════════════════════╗
║ 🛠️ FUNCTION       : CreateSMESupplier                                                            ║
║ 👨‍💻 DEVELOPER      : Rishikesh Patil (KUBERAIN INDUSTRY)                                          ║
║ 🎯 WHAT IT DOES   : Inserts a new MSME vendor profile specifically into SQLite sme_suppliers.    ║
║ 🏛️ ARCHITECTURE   : Specialized insertion procedure ensuring compliance attributes and plant     ║
║                     metrics are bound to secondary MSME data structures.                         ║
╚══════════════════════════════════════════════════════════════════════════════════════════════════╝
*/
func CreateSMESupplier(s Supplier) error {
	query := `INSERT INTO sme_suppliers (company_name, contact_email, phone, city, state, gst_number, msme_reg_number, iso_standard, is_verified, plant_area_sq_ft, worker_count, capabilities_summary, nda_signed) 
              VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := database.DB.Exec(
		query,
		s.CompanyName,
		s.ContactEmail,
		s.Phone,
		s.City,
		s.State,
		s.GSTNumber,
		s.MSMERegNumber,
		s.ISOStandard,
		s.IsVerified,
		s.PlantAreaSqFt,
		s.WorkerCount,
		s.CapabilitiesSummary,
		s.NDASigned,
	)
	return err
}

/*
╔══════════════════════════════════════════════════════════════════════════════════════════════════╗
║ 🛠️ FUNCTION       : UpdateSMEVerificationStatus                                                  ║
║ 👨‍💻 DEVELOPER      : Rishikesh Patil (KUBERAIN INDUSTRY)                                          ║
║ 🎯 WHAT IT DOES   : Updates the verification standing of an MSME supplier record.                ║
║ 🏛️ ARCHITECTURE   : Parameterized update operation targeting the secondary sme_suppliers table   ║
║                     using explicit boolean flags.                                                ║
╚══════════════════════════════════════════════════════════════════════════════════════════════════╝
*/
func UpdateSMEVerificationStatus(id int64, isVerified bool) error {
	query := `UPDATE sme_suppliers SET is_verified = ? WHERE id = ?`
	_, err := database.DB.Exec(query, isVerified, id)
	return err
}

/*
╔══════════════════════════════════════════════════════════════════════════════════════════════════╗
║ 🛠️ FUNCTION       : GetCapableSuppliersForRFQ                                                    ║
║ 👨‍💻 DEVELOPER      : Rishikesh Patil (KUBERAIN INDUSTRY)                                          ║
║ 🎯 WHAT IT DOES   : Intelligent matching engine querying suppliers based on category or materials.║
║ 🏛️ ARCHITECTURE   : Performs relational joins (LEFT JOIN supplier_capabilities) with wildcard  ║
║                     pattern matching, featuring an automatic fallback to top-rated general vendors.║
╚══════════════════════════════════════════════════════════════════════════════════════════════════╝
*/
func GetCapableSuppliersForRFQ(category string, material string) ([]Supplier, error) {
	var suppliers []Supplier

	// Log function entry and input parameters
	log.Printf("[DEBUG] [GetCapableSuppliersForRFQ] Function called with category=%q, material=%q", category, material)

	// Query suppliers whose capabilities or verification match the RFQ needs
	query := `SELECT DISTINCT s.id, s.company_name, s.city, s.state, s.contact_email, s.phone, 
              s.gst_number, s.msme_reg_number, s.is_verified, s.iso_standard, s.plant_area_sq_ft, 
              s.worker_count, s.rating, s.capabilities_summary, s.nda_signed, s.created_at
              FROM suppliers s
              LEFT JOIN supplier_capabilities sc ON s.id = sc.supplier_id
              WHERE s.is_verified = 1 AND (sc.category LIKE ? OR sc.materials_handled LIKE ? OR s.capabilities_summary LIKE ?)`

	searchTerm := "%" + category + "%"
	materialTerm := "%" + material + "%"

	log.Printf("[DEBUG] [GetCapableSuppliersForRFQ] Executing main query with searchTerm=%q, materialTerm=%q", searchTerm, materialTerm)

	rows, err := database.DB.Query(query, searchTerm, materialTerm, searchTerm)
	if err != nil {
		log.Printf("[ERROR] [GetCapableSuppliersForRFQ] Query execution failed: %v", err)
		return suppliers, err
	}
	defer rows.Close()

	scanCount := 0
	for rows.Next() {
		var sup Supplier
		err := rows.Scan(
			&sup.ID, &sup.CompanyName, &sup.City, &sup.State, &sup.ContactEmail, &sup.Phone,
			&sup.GSTNumber, &sup.MSMERegNumber, &sup.IsVerified, &sup.ISOStandard, &sup.PlantAreaSqFt,
			&sup.WorkerCount, &sup.Rating, &sup.CapabilitiesSummary, &sup.NDASigned, &sup.CreatedAt,
		)
		if err != nil {
			log.Printf("[WARN] [GetCapableSuppliersForRFQ] Row scan error on row index %d: %v", scanCount, err)
			continue
		}
		suppliers = append(suppliers, sup)
		scanCount++
	}

	log.Printf("[DEBUG] [GetCapableSuppliersForRFQ] Main query matched and successfully scanned %d suppliers", len(suppliers))

	// Fallback: If no capability match found, return top verified suppliers as general candidates
	if len(suppliers) == 0 {
		log.Printf("[INFO] [GetCapableSuppliersForRFQ] No strict capability match found. Fetching top verified general suppliers.")

		fallbackQuery := `SELECT id, company_name, city, state, contact_email, phone, gst_number, msme_reg_number, 
                          is_verified, iso_standard, plant_area_sq_ft, worker_count, rating, capabilities_summary, nda_signed, created_at 
                          FROM suppliers WHERE is_verified = 1 LIMIT 5`

		log.Printf("[DEBUG] [GetCapableSuppliersForRFQ] Executing fallback query")
		fRows, fErr := database.DB.Query(fallbackQuery)
		if fErr != nil {
			log.Printf("[ERROR] [GetCapableSuppliersForRFQ] Fallback query execution failed: %v", fErr)
		} else {
			defer fRows.Close()
			fallbackCount := 0
			for fRows.Next() {
				var sup Supplier
				if scanErr := fRows.Scan(
					&sup.ID, &sup.CompanyName, &sup.City, &sup.State, &sup.ContactEmail, &sup.Phone,
					&sup.GSTNumber, &sup.MSMERegNumber, &sup.IsVerified, &sup.ISOStandard, &sup.PlantAreaSqFt,
					&sup.WorkerCount, &sup.Rating, &sup.CapabilitiesSummary, &sup.NDASigned, &sup.CreatedAt,
				); scanErr != nil {
					log.Printf("[WARN] [GetCapableSuppliersForRFQ] Fallback row scan error: %v", scanErr)
					continue
				}
				suppliers = append(suppliers, sup)
				fallbackCount++
			}
			log.Printf("[DEBUG] [GetCapableSuppliersForRFQ] Fallback added %d general suppliers", fallbackCount)
		}
	}

	log.Printf("[DEBUG] [GetCapableSuppliersForRFQ] Returning total of %d suppliers", len(suppliers))
	return suppliers, nil
}

/*
╔══════════════════════════════════════════════════════════════════════════════════════════════════╗
║ 🛠️ FUNCTION       : GetAllSuppliers                                                              ║
║ 👨‍💻 DEVELOPER      : Rishikesh Patil (KUBERAIN INDUSTRY)                                          ║
║ 🎯 WHAT IT DOES   : Retrieves all onboarded SME suppliers sorted by priority and rating.         ║
║ 🏛️ ARCHITECTURE   : Employs multi-column sorting prioritization (ORDER BY is_verified DESC,      ║
║                     rating DESC) to bubble up trusted verified vendors in internal views.        ║
╚══════════════════════════════════════════════════════════════════════════════════════════════════╝
*/
func GetAllSuppliers() ([]Supplier, error) {
	var suppliers []Supplier

	query := `SELECT id, company_name, city, state, contact_email, phone, gst_number, msme_reg_number, 
              is_verified, iso_standard, plant_area_sq_ft, worker_count, rating, capabilities_summary, 
              nda_signed, created_at 
              FROM suppliers 
              ORDER BY is_verified DESC, rating DESC, created_at DESC`

	rows, err := database.DB.Query(query)
	if err != nil {
		log.Printf("[ERROR] [GetAllSuppliers] Query execution failed: %v", err)
		return suppliers, err
	}
	defer rows.Close()

	for rows.Next() {
		var sup Supplier
		err := rows.Scan(
			&sup.ID, &sup.CompanyName, &sup.City, &sup.State, &sup.ContactEmail, &sup.Phone,
			&sup.GSTNumber, &sup.MSMERegNumber, &sup.IsVerified, &sup.ISOStandard, &sup.PlantAreaSqFt,
			&sup.WorkerCount, &sup.Rating, &sup.CapabilitiesSummary, &sup.NDASigned, &sup.CreatedAt,
		)
		if err != nil {
			log.Printf("[WARN] [GetAllSuppliers] Row scan error: %v", err)
			continue
		}
		suppliers = append(suppliers, sup)
	}

	return suppliers, nil
}

/*
╔══════════════════════════════════════════════════════════════════════════════════════════════════╗
║ 🛠️ FUNCTION       : ToggleSupplierVerification                                                   ║
║ 👨‍💻 DEVELOPER      : Rishikesh Patil (KUBERAIN INDUSTRY)                                          ║
║ 🎯 WHAT IT DOES   : Dynamically flips a supplier's verification state between 1 and 0.           ║
║ 🏛️ ARCHITECTURE   : Utilizes conditional SQL update expressions (CASE WHEN is_verified = 1 ...)  ║
║                     to toggle states atomically without requiring prior memory-load roundtrips.    ║
╚══════════════════════════════════════════════════════════════════════════════════════════════════╝
*/
func ToggleSupplierVerification(supplierID int) error {
	query := `UPDATE suppliers SET is_verified = CASE WHEN is_verified = 1 THEN 0 ELSE 1 END WHERE id = ?`
	stmt, err := database.DB.Prepare(query)
	if err != nil {
		log.Printf("[ERROR] [ToggleSupplierVerification] Statement preparation failed: %v", err)
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(supplierID)
	if err != nil {
		log.Printf("[ERROR] [ToggleSupplierVerification] Execution failed for Supplier ID %d: %v", supplierID, err)
		return err
	}

	log.Printf("[SUCCESS] [ToggleSupplierVerification] Toggled verification for Supplier ID %d", supplierID)
	return nil
}

/*
╔══════════════════════════════════════════════════════════════════════════════════════════════════╗
║ 🛠️ FUNCTION       : GetPublicVerifiedSuppliers                                                   ║
║ 👨‍💻 DEVELOPER      : Rishikesh Patil (KUBERAIN INDUSTRY)                                          ║
║ 🎯 WHAT IT DOES   : Retrieves verified SME suppliers specifically for public-facing portals.     ║
║ 🏛️ ARCHITECTURE   : Restricts query results strictly to verified vendors (WHERE is_verified = 1) ║
║                     sorted by highest ratings, contrasting with unfiltered admin listings.       ║
╚══════════════════════════════════════════════════════════════════════════════════════════════════╝
*/
func GetPublicVerifiedSuppliers() ([]Supplier, error) {
	var suppliers []Supplier

	query := `SELECT id, company_name, city, state, contact_email, phone, gst_number, msme_reg_number, 
              is_verified, iso_standard, plant_area_sq_ft, worker_count, rating, capabilities_summary, 
              nda_signed, created_at 
              FROM suppliers 
              WHERE is_verified = 1 
              ORDER BY rating DESC, created_at DESC`

	rows, err := database.DB.Query(query)
	if err != nil {
		log.Printf("[ERROR] [GetPublicVerifiedSuppliers] Query execution failed: %v", err)
		return suppliers, err
	}
	defer rows.Close()

	for rows.Next() {
		var sup Supplier
		err := rows.Scan(
			&sup.ID, &sup.CompanyName, &sup.City, &sup.State, &sup.ContactEmail, &sup.Phone,
			&sup.GSTNumber, &sup.MSMERegNumber, &sup.IsVerified, &sup.ISOStandard, &sup.PlantAreaSqFt,
			&sup.WorkerCount, &sup.Rating, &sup.CapabilitiesSummary, &sup.NDASigned, &sup.CreatedAt,
		)
		if err != nil {
			log.Printf("[WARN] [GetPublicVerifiedSuppliers] Row scan error: %v", err)
			continue
		}
		suppliers = append(suppliers, sup)
	}

	return suppliers, nil
}

/*
╔══════════════════════════════════════════════════════════════════════════════════════════════════╗
║ 🛠️ FUNCTION       : RegisterNewSMESupplier                                                       ║
║ 👨‍💻 DEVELOPER      : Rishikesh Patil (KUBERAIN INDUSTRY)                                          ║
║ 🎯 WHAT IT DOES   : Handles multi-entity vendor onboarding (Profile + Capability + Machines)     ║
║                     atomically within a single transaction.                                      ║
║ 🏛️ ARCHITECTURE   : The most comprehensive ACID insertion pipeline in the system. Wraps multiple ║
║                     dependent table inserts in database transactions (Begin, Commit, Rollback)   ║
║                     to prevent partial database states upon failure.                             ║
╚══════════════════════════════════════════════════════════════════════════════════════════════════╝
*/
func RegisterNewSMESupplier(sup Supplier, cap SupplierCapability, machines []MachineStatus) error {
	tx, err := database.DB.Begin()
	if err != nil {
		log.Printf("[ERROR] [RegisterNewSMESupplier] Failed to begin transaction: %v", err)
		return err
	}
	defer tx.Rollback()

	// 1. Insert Supplier
	supplierQuery := `INSERT INTO suppliers (company_name, city, state, contact_email, phone, gst_number, 
                      msme_reg_number, is_verified, iso_standard, plant_area_sq_ft, worker_count, 
                      rating, capabilities_summary, nda_signed) 
                      VALUES (?, ?, ?, ?, ?, ?, ?, 0, ?, ?, ?, 4.5, ?, ?)`

	res, err := tx.Exec(supplierQuery, sup.CompanyName, sup.City, sup.State, sup.ContactEmail, sup.Phone,
		sup.GSTNumber, sup.MSMERegNumber, sup.ISOStandard, sup.PlantAreaSqFt, sup.WorkerCount,
		sup.CapabilitiesSummary, sup.NDASigned)
	if err != nil {
		log.Printf("[ERROR] [RegisterNewSMESupplier] Supplier insertion failed: %v", err)
		return err
	}

	supplierID64, err := res.LastInsertId()
	if err != nil {
		log.Printf("[ERROR] [RegisterNewSMESupplier] Failed to retrieve last insert ID: %v", err)
		return err
	}
	supplierID := int(supplierID64)

	// 2. Insert Supplier Capability
	capQuery := `INSERT INTO supplier_capabilities (supplier_id, category, machining_type, max_tolerance, 
                 max_component_dim, materials_handled, capacity_per_month) 
                 VALUES (?, ?, ?, ?, ?, ?, ?)`

	_, err = tx.Exec(capQuery, supplierID, cap.Category, cap.MachiningType, cap.MaxTolerance,
		cap.MaxComponentDim, cap.MaterialsHandled, cap.CapacityPerMonth)
	if err != nil {
		log.Printf("[ERROR] [RegisterNewSMESupplier] Capability insertion failed: %v", err)
		return err
	}

	// 3. Insert Multiple Machine Statuses
	macQuery := `INSERT INTO machine_statuses (supplier_id, machine_name, is_operational, last_calibration, next_service_due, notes) 
                 VALUES (?, ?, 1, ?, ?, ?)`

	for _, mac := range machines {
		// Skip empty entries if any rogue row exists
		if mac.MachineName == "" {
			continue
		}
		_, err = tx.Exec(macQuery, supplierID, mac.MachineName, mac.LastCalibration, mac.NextServiceDue, mac.Notes)
		if err != nil {
			log.Printf("[ERROR] [RegisterNewSMESupplier] Machine status insertion failed for '%s': %v", mac.MachineName, err)
			return err
		}
	}

	// Commit Transaction
	if err := tx.Commit(); err != nil {
		log.Printf("[ERROR] [RegisterNewSMESupplier] Transaction commit failed: %v", err)
		return err
	}

	log.Printf("[SUCCESS] [RegisterNewSMESupplier] Successfully registered SME supplier ID %d with %d machines", supplierID, len(machines))
	return nil
}

/*
╔══════════════════════════════════════════════════════════════════════════════════════════════════╗
║ 🛠️ FUNCTION       : GetPaginatedSuppliers                                                        ║
║ 👨‍💻 DEVELOPER      : Rishikesh Patil (KUBERAIN INDUSTRY)                                          ║
║ 🎯 WHAT IT DOES   : Advanced dashboard query builder supporting dynamic filtering, multi-column  ║
║                     text searches, row counting, and pagination offsets.                         ║
║ 🏛️ ARCHITECTURE   : Combines dynamic WHERE clause generation with separate count and limit       ║
║                     queries, delivering comprehensive pagination metadata structures.            ║
╚══════════════════════════════════════════════════════════════════════════════════════════════════╝
*/
func GetPaginatedSuppliers(filter string, search string, page int, pageSize int) (PaginatedResult, error) {
	var suppliers []Supplier
	offset := (page - 1) * pageSize

	// Base query clauses
	whereClause := "WHERE 1=1"
	var args []interface{}

	if filter == "approved" {
		whereClause += " AND is_verified = 1"
	} else if filter == "pending" {
		whereClause += " AND is_verified = 0"
	}

	if search != "" {
		whereClause += " AND (company_name LIKE ? OR city LIKE ? OR state LIKE ? OR gst_number LIKE ?)"
		searchTerm := "%" + search + "%"
		args = append(args, searchTerm, searchTerm, searchTerm, searchTerm)
	}

	// 1. Get Total Count for Pagination Metadata
	countQuery := "SELECT COUNT(*) FROM suppliers " + whereClause
	var totalRows int
	err := database.DB.QueryRow(countQuery, args...).Scan(&totalRows)
	if err != nil {
		log.Printf("[ERROR] [GetPaginatedSuppliers] Count query failed: %v", err)
		return PaginatedResult{}, err
	}

	totalPages := (totalRows + pageSize - 1) / pageSize
	if totalPages == 0 {
		totalPages = 1
	}

	// 2. Fetch Paginated Records
	dataQuery := `SELECT id, company_name, city, state, contact_email, phone, gst_number, msme_reg_number, 
                  is_verified, iso_standard, plant_area_sq_ft, worker_count, rating, capabilities_summary, 
                  nda_signed, created_at 
                  FROM suppliers ` + whereClause + ` ORDER BY created_at DESC LIMIT ? OFFSET ?`

	args = append(args, pageSize, offset)

	rows, err := database.DB.Query(dataQuery, args...)
	if err != nil {
		log.Printf("[ERROR] [GetPaginatedSuppliers] Data query failed: %v", err)
		return PaginatedResult{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var sup Supplier
		err := rows.Scan(
			&sup.ID, &sup.CompanyName, &sup.City, &sup.State, &sup.ContactEmail, &sup.Phone,
			&sup.GSTNumber, &sup.MSMERegNumber, &sup.IsVerified, &sup.ISOStandard, &sup.PlantAreaSqFt,
			&sup.WorkerCount, &sup.Rating, &sup.CapabilitiesSummary, &sup.NDASigned, &sup.CreatedAt,
		)
		if err != nil {
			log.Printf("[WARN] [GetPaginatedSuppliers] Row scan error: %v", err)
			continue
		}
		suppliers = append(suppliers, sup)
	}

	return PaginatedResult{
		Suppliers:   suppliers,
		TotalPages:  totalPages,
		CurrentPage: page,
		Filter:      filter,
		Search:      search,
	}, nil
}

/*
╔══════════════════════════════════════════════════════════════════════════════════════════════════╗
║ 🛠️ FUNCTION       : GetAllSuppliersPaginatedWithFilter                                           ║
║ 👨‍💻 DEVELOPER      : Rishikesh Manohar Patil (KUBERAIN INDUSTRY)                                  ║
║ 🎯 WHAT IT DOES   : Queries supplier records with dynamic filtering, search, and pagination.     ║
║ 🏛️ ARCHITECTURE   : Parameterized pagination query execution with integrated error handling.     ║
╚══════════════════════════════════════════════════════════════════════════════════════════════════╝
*/

func GetAllSuppliersPaginatedWithFilter(page int, filter string, search string) ([]Supplier, error) {
	log.Printf("[DEBUG] [GetAllSuppliersPaginatedWithFilter] Entry: page=%d, filter=%q, search=%q", page, filter, search)

	limit := 10
	if page < 1 {
		log.Printf("[DEBUG] [GetAllSuppliersPaginatedWithFilter] Page %d is less than 1, defaulting to page 1", page)
		page = 1
	}
	offset := (page - 1) * limit
	log.Printf("[DEBUG] [GetAllSuppliersPaginatedWithFilter] Calculated pagination: limit=%d, offset=%d", limit, offset)

	query := `SELECT id, company_name, city, state, contact_email, phone, gst_number, msme_reg_number, is_verified, iso_standard, plant_area_sq_ft, worker_count, rating, capabilities_summary, nda_signed, created_at FROM suppliers WHERE 1=1`
	var args []interface{}

	filter = strings.ToLower(filter)
	// Apply Filter Tab Logic
	if filter == "approved" {
		query += ` AND is_verified = 1`
		log.Printf("[DEBUG] [GetAllSuppliersPaginatedWithFilter] Applied filter: approved (is_verified = 1)")
	} else if filter == "pending" {
		query += ` AND is_verified = 0`
		log.Printf("[DEBUG] [GetAllSuppliersPaginatedWithFilter] Applied filter: pending (is_verified = 0)")
	} else {
		log.Printf("[DEBUG] [GetAllSuppliersPaginatedWithFilter] Filter set to 'all' or unhandled value %q; no verification constraint applied", filter)
	}

	// Apply Search Query Logic
	if search != "" {
		query += ` AND (company_name LIKE ? OR city LIKE ? OR gst_number LIKE ?)`
		searchPattern := "%" + search + "%"
		args = append(args, searchPattern, searchPattern, searchPattern)
		log.Printf("[DEBUG] [GetAllSuppliersPaginatedWithFilter] Applied search pattern %q to company_name, city, and gst_number", searchPattern)
	} else {
		log.Printf("[DEBUG] [GetAllSuppliersPaginatedWithFilter] No search query provided")
	}

	query += ` ORDER BY created_at DESC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)

	log.Printf("[INFO] [GetAllSuppliersPaginatedWithFilter] Executing query: %s | Args: %+v", query, args)

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		log.Printf("[ERROR] [GetAllSuppliersPaginatedWithFilter] Failed to execute supplier query: %v", err)
		return nil, err
	}
	defer rows.Close()

	var suppliers []Supplier
	rowCount := 0
	for rows.Next() {
		rowCount++
		var s Supplier
		err := rows.Scan(
			&s.ID, &s.CompanyName, &s.City, &s.State, &s.ContactEmail, &s.Phone,
			&s.GSTNumber, &s.MSMERegNumber, &s.IsVerified, &s.ISOStandard,
			&s.PlantAreaSqFt, &s.WorkerCount, &s.Rating, &s.CapabilitiesSummary,
			&s.NDASigned, &s.CreatedAt,
		)
		if err != nil {
			log.Printf("[WARN] [GetAllSuppliersPaginatedWithFilter] Failed to scan row #%d: %v", rowCount, err)
			continue
		}
		log.Printf("[DEBUG] [GetAllSuppliersPaginatedWithFilter] Successfully scanned Supplier ID=%d (%s)", s.ID, s.CompanyName)
		suppliers = append(suppliers, s)
	}

	if err = rows.Err(); err != nil {
		log.Printf("[ERROR] [GetAllSuppliersPaginatedWithFilter] Row iteration error: %v", err)
		return nil, err
	}

	log.Printf("[INFO] [GetAllSuppliersPaginatedWithFilter] Successfully retrieved %d supplier records for Page=%d, Filter=%q, Search=%q", len(suppliers), page, filter, search)
	return suppliers, nil
}

/*
╔══════════════════════════════════════════════════════════════════════════════════════════════════╗
║ 🛠️ FUNCTION       : SupplierDetailsPage                                                      ║
║ 👨‍💻 DEVELOPER      : Rishikesh Manohar Patil (KUBERAIN INDUSTRY)                                  ║
║ 🎯 WHAT IT DOES   : Queries relational tables for supplier profile, capabilities, and machine    ║
║                     fleet inventory by supplier ID, checking errors and returning ViewModel.     ║
╚══════════════════════════════════════════════════════════════════════════════════════════════════╝
*/
func SupplierDetailsPage(supplierID int) (SupplierDetails, error) {
	if supplierID <= 0 {
		log.Printf("[WARN] [SupplierDetailsPage] Invalid or missing supplier ID: %d", supplierID)
		return SupplierDetails{}, fmt.Errorf("invalid supplier ID: %d", supplierID)
	}

	// 1. Fetch Supplier Profile
	var s Supplier
	querySupplier := `SELECT id, company_name, city, state, contact_email, phone, gst_number, msme_reg_number, is_verified, iso_standard, plant_area_sq_ft, worker_count, rating, capabilities_summary, nda_signed, created_at 
                      FROM suppliers WHERE id = ?`

	err := database.DB.QueryRow(querySupplier, supplierID).Scan(
		&s.ID, &s.CompanyName, &s.City, &s.State, &s.ContactEmail, &s.Phone,
		&s.GSTNumber, &s.MSMERegNumber, &s.IsVerified, &s.ISOStandard,
		&s.PlantAreaSqFt, &s.WorkerCount, &s.Rating, &s.CapabilitiesSummary,
		&s.NDASigned, &s.CreatedAt,
	)
	if err != nil {
		log.Printf("[ERROR] [SupplierDetailsPage] Supplier not found for ID %d: %v", supplierID, err)
		return SupplierDetails{}, err
	}

	// 2. Fetch Supplier Capabilities
	var cap SupplierCapability
	queryCap := `SELECT id, supplier_id, category, machining_type, max_tolerance, max_component_dim, materials_handled, capacity_per_month 
                 FROM supplier_capabilities WHERE supplier_id = ?`
	_ = database.DB.QueryRow(queryCap, supplierID).Scan(
		&cap.ID, &cap.SupplierID, &cap.Category, &cap.MachiningType,
		&cap.MaxTolerance, &cap.MaxComponentDim, &cap.MaterialsHandled, &cap.CapacityPerMonth,
	)

	// 3. Fetch Machine Fleet
	queryMachines := `SELECT id, supplier_id, machine_name, is_operational, last_calibration, next_service_due, notes 
                      FROM machine_statuses WHERE supplier_id = ?`
	rows, err := database.DB.Query(queryMachines, supplierID)
	var machines []MachineStatus
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var m MachineStatus
			if scanErr := rows.Scan(&m.ID, &m.SupplierID, &m.MachineName, &m.IsOperational, &m.LastCalibration, &m.NextServiceDue, &m.Notes); scanErr == nil {
				machines = append(machines, m)
			}
		}
	}

	log.Printf("[INFO] [SupplierDetailsPage] Successfully loaded details for supplier ID: %d", supplierID)

	return SupplierDetails{
		Title:      s.CompanyName + " - Audit Profile",
		Supplier:   s,
		Capability: cap,
		Machines:   machines,
	}, nil
}

/*
╔══════════════════════════════════════════════════════════════════════════════════════════════════╗
║ 🛠️ FUNCTION       : GetWorkPackageSuppliers                                                  ║
║ 👨‍💻 DEVELOPER      : Rishikesh Manohar Patil (KUBERAIN INDUSTRY)                                  ║
║ 🎯 WHAT IT DOES   : Validates the work package ID and queries relational tables to retrieve all  ║
║                     assigned SME suppliers, their assignment status, and formatted dates.        ║
╚══════════════════════════════════════════════════════════════════════════════════════════════════╝
*/

func GetWorkPackageSuppliers(wpId string) ([]SupplierResponse, error) {
	wpID, err := strconv.Atoi(wpId)
	if err != nil {
		return nil, fmt.Errorf("invalid work package ID %q: %w", wpId, err)
	}

	query := `
		SELECT 
			s.id, 
			COALESCE(s.company_name, 'Unknown Supplier') AS name, 
			wps.assignment_status, 
			wps.assigned_at
		FROM work_package_suppliers wps
		JOIN suppliers s ON wps.supplier_id = s.id
		WHERE wps.work_package_id = ?
	`

	rows, err := database.DB.Query(query, wpID)
	if err != nil {
		return nil, fmt.Errorf("database error querying suppliers: %w", err)
	}
	defer rows.Close()

	suppliers := []SupplierResponse{}
	for rows.Next() {
		var sup SupplierResponse
		var assignedAt sql.NullString

		if err := rows.Scan(&sup.ID, &sup.Name, &sup.Status, &assignedAt); err != nil {
			return nil, fmt.Errorf("error scanning supplier row: %w", err)
		}

		if assignedAt.Valid {
			if len(assignedAt.String) >= 10 {
				sup.Date = assignedAt.String[:10]
			} else {
				sup.Date = assignedAt.String
			}
		}

		suppliers = append(suppliers, sup)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating supplier rows: %w", err)
	}

	return suppliers, nil
}

/*
╔══════════════════════════════════════════════════════════════════════════════════════════════════╗
║ 🛠️ FUNCTION       : UpdateSupplierStatus                                                     ║
║ 👨‍💻 DEVELOPER      : Rishikesh Manohar Patil (KUBERAIN INDUSTRY)                                  ║
║ 🎯 WHAT IT DOES   : Validates the supplier ID and target status with step-by-step debug logs,    ║
║                     updates the suppliers table, and verifies row modification.                  ║
╚══════════════════════════════════════════════════════════════════════════════════════════════════╝
*/
func UpdateSupplierStatus(supplierIDStr string, newStatus string) error {
	log.Printf("[DEBUG] [UpdateSupplierStatus] Starting update: supplierIDStr=%q, newStatus=%q", supplierIDStr, newStatus)

	supplierID, err := strconv.Atoi(supplierIDStr)
	if err != nil {
		log.Printf("[WARN] [UpdateSupplierStatus] Failed to parse supplierIDStr=%q to int: %v", supplierIDStr, err)
		return fmt.Errorf("invalid supplier ID %q: %w", supplierIDStr, err)
	}
	log.Printf("[DEBUG] [UpdateSupplierStatus] Parsed supplierID=%d", supplierID)

	canonicalStatus := ""

	newStatus = strings.ToLower(newStatus)
	// Apply Filter Tab Logic
	if newStatus == "approved" {
		canonicalStatus = `1`
		log.Printf("[DEBUG] [GetAllSuppliersPaginatedWithFilter] Applied filter: approved (is_verified = 1)")
	} else {
		canonicalStatus = `0`
	}

	query := `UPDATE suppliers SET is_verified = ? , created_at = CURRENT_TIMESTAMP WHERE id = ?`
	log.Printf("[DEBUG] [UpdateSupplierStatus] Executing query: %s | Args: [status=%q, id=%d]", query, canonicalStatus, supplierID)

	res, err := database.DB.Exec(query, canonicalStatus, supplierID)
	if err != nil {
		log.Printf("[ERROR] [UpdateSupplierStatus] SQL Exec failed for supplierID=%d: %v", supplierID, err)
		return fmt.Errorf("database error updating supplier status: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		log.Printf("[ERROR] [UpdateSupplierStatus] Failed to retrieve RowsAffected for supplierID=%d: %v", supplierID, err)
		return fmt.Errorf("error checking affected rows: %w", err)
	}
	log.Printf("[DEBUG] [UpdateSupplierStatus] RowsAffected=%d for supplierID=%d", rowsAffected, supplierID)

	if rowsAffected == 0 {
		log.Printf("[WARN] [UpdateSupplierStatus] No supplier record found with id=%d (0 rows affected)", supplierID)
		return sql.ErrNoRows
	}

	log.Printf("[SUCCESS] [UpdateSupplierStatus] Successfully updated supplierID=%d to status=%q", supplierID, canonicalStatus)
	return nil
}

// GetAllVerifiedSuppliers fetches all verified SMEs without mutating GetCapableSuppliersForRFQ.
func GetAllVerifiedSuppliers() ([]Supplier, error) {
	var suppliers []Supplier
	query := `SELECT id, company_name, city, state, contact_email, phone, gst_number, msme_reg_number, 
              is_verified, iso_standard, plant_area_sq_ft, worker_count, rating, capabilities_summary, nda_signed, created_at 
              FROM suppliers WHERE is_verified = 1`

	rows, err := database.DB.Query(query)
	if err != nil {
		log.Printf("[ERROR] [GetAllVerifiedSuppliers] Query execution failed: %v", err)
		return suppliers, err
	}
	defer rows.Close()

	for rows.Next() {
		var sup Supplier
		if err := rows.Scan(
			&sup.ID, &sup.CompanyName, &sup.City, &sup.State, &sup.ContactEmail, &sup.Phone,
			&sup.GSTNumber, &sup.MSMERegNumber, &sup.IsVerified, &sup.ISOStandard, &sup.PlantAreaSqFt,
			&sup.WorkerCount, &sup.Rating, &sup.CapabilitiesSummary, &sup.NDASigned, &sup.CreatedAt,
		); err != nil {
			log.Printf("[WARN] [GetAllVerifiedSuppliers] Row scan error: %v", err)
			continue
		}
		suppliers = append(suppliers, sup)
	}
	return suppliers, nil
}

// GetMatchingSuppliers returns verified suppliers matching an optional category/keyword filter.
func GetMatchingSuppliers(category string) ([]MatchingSupplier, error) {
	category = strings.TrimSpace(category)

	var (
		rows *sql.Rows
		err  error
	)

	if category != "" {
		like := "%" + category + "%"
		rows, err = database.DB.Query(`
			SELECT id, company_name, COALESCE(city, ''), COALESCE(state, ''), COALESCE(rating, 0)
			FROM suppliers
			WHERE LOWER(COALESCE(is_verified, '')) IN ('true', '1', 'approved', 'verified')
			  AND (
				LOWER(COALESCE(capabilities_summary, '')) LIKE LOWER(?)
				OR LOWER(COALESCE(company_name, '')) LIKE LOWER(?)
			  )
			ORDER BY rating DESC, company_name ASC
		`, like, like)
	} else {
		rows, err = database.DB.Query(`
			SELECT id, company_name, COALESCE(city, ''), COALESCE(state, ''), COALESCE(rating, 0)
			FROM suppliers
			WHERE LOWER(COALESCE(is_verified, '')) IN ('true', '1', 'approved', 'verified')
			ORDER BY rating DESC, company_name ASC
		`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	suppliers := make([]MatchingSupplier, 0)
	for rows.Next() {
		var s MatchingSupplier
		if err := rows.Scan(&s.ID, &s.CompanyName, &s.City, &s.State, &s.Rating); err != nil {
			log.Printf("[WARN] [models.GetMatchingSuppliers] Scan error: %v", err)
			continue
		}
		suppliers = append(suppliers, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return suppliers, nil
}

/*
╔══════════════════════════════════════════════════════════════════════════════════════════════════╗
║ 🛠️ FUNCTION       : AssignSupplierToWorkPackage                                                  ║
║ 👨‍💻 DEVELOPER      : Rishikesh Manohar Patil (KUBERAIN INDUSTRY)                                  ║
║ 🎯 WHAT IT DOES   : Checks for duplicate supplier assignment on a work package with debug logs,   ║
║                     inserts into work_package_suppliers, and records an audit history entry.     ║
╚══════════════════════════════════════════════════════════════════════════════════════════════════╝
*/
func AssignSupplierToWorkPackage(payload AssignSupplierPayload) (int64, error) {
	start := time.Now()
	log.Printf("[DEBUG] [AssignSupplierToWorkPackage] Starting assignment: wp_id=%d supplier_id=%d boq=%q notes=%q",
		payload.WorkPackageID, payload.SupplierID, payload.AllocationNotes)

	var exists int
	err := database.DB.QueryRow(
		`SELECT COUNT(1) FROM work_package_suppliers WHERE work_package_id = ? AND supplier_id = ?`,
		payload.WorkPackageID, payload.SupplierID,
	).Scan(&exists)
	if err != nil {
		log.Printf("[ERROR] [AssignSupplierToWorkPackage] Duplicate check failed for wp_id=%d supplier_id=%d: %v (elapsed=%v)",
			payload.WorkPackageID, payload.SupplierID, err, time.Since(start))
		return 0, err
	}

	log.Printf("[DEBUG] [AssignSupplierToWorkPackage] Duplicate check result for wp_id=%d su pplier_id=%d: exists=%d",
		payload.WorkPackageID, payload.SupplierID, exists)

	if exists > 0 {
		log.Printf("[WARN] [AssignSupplierToWorkPackage] Supplier already assigned: wp_id=%d supplier_id=%d (elapsed=%v)",
			payload.WorkPackageID, payload.SupplierID, time.Since(start))
		return 0, utility.ErrSupplierAlreadyAssigned
	}

	now := time.Now().UTC().Format(time.RFC3339)
	status := "Assigned"

	log.Printf("[DEBUG] [AssignSupplierToWorkPackage] Inserting into work_package_suppliers: wp_id=%d supplier_id=%d status=%q assigned_at=%s",
		payload.WorkPackageID, payload.SupplierID, status, now)

	res, err := database.DB.Exec(`
		INSERT INTO work_package_suppliers
			(work_package_id, supplier_id, assignment_status, allocation_notes, assigned_at)
		VALUES (?, ?, ?, ?, ?)
	`, payload.WorkPackageID, payload.SupplierID, status, payload.AllocationNotes, now)
	if err != nil {
		log.Printf("[ERROR] [AssignSupplierToWorkPackage] Insert failed into work_package_suppliers for wp_id=%d supplier_id=%d: %v (elapsed=%v)",
			payload.WorkPackageID, payload.SupplierID, err, time.Since(start))
		return 0, err
	}

	assignmentID, err := res.LastInsertId()
	if err != nil {
		log.Printf("[WARN] [AssignSupplierToWorkPackage] Failed to retrieve LastInsertId for wp_id=%d supplier_id=%d: %v",
			payload.WorkPackageID, payload.SupplierID, err)
	}

	// Build history description including BOQ & allocation notes when present
	historyDesc := fmt.Sprintf("Assigned SME supplier #%d to work package #%d (status: %s, date: %s)",
		payload.SupplierID, payload.WorkPackageID, status, now)
	// if strings.TrimSpace(payload.TechnicalBOQDetails) != "" {
	// 	historyDesc += fmt.Sprintf(" | BOQ: %s", strings.TrimSpace(payload.TechnicalBOQDetails))
	// }
	if strings.TrimSpace(payload.AllocationNotes) != "" {
		historyDesc += fmt.Sprintf(" | Notes: %s", strings.TrimSpace(payload.AllocationNotes))
	}

	log.Printf("[DEBUG] [AssignSupplierToWorkPackage] Recording history entry: wp_id=%d supplier_id=%d date=%s desc=%q",
		payload.WorkPackageID, payload.SupplierID, now, historyDesc)

	_, histErr := database.DB.Exec(`
		INSERT INTO work_package_supplier_history
			(work_package_id, supplier_id, action_status, description, created_at)
		VALUES (?, ?, ?, ?, ?)
	`, payload.WorkPackageID, payload.SupplierID, status, historyDesc, now)
	if histErr != nil {
		log.Printf("[ERROR] [AssignSupplierToWorkPackage] Failed to insert history record for wp_id=%d supplier_id=%d: %v",
			payload.WorkPackageID, payload.SupplierID, histErr)
		return assignmentID, histErr
	}

	log.Printf("[SUCCESS] [AssignSupplierToWorkPackage] Completed assignment: assignment_id=%d wp_id=%d supplier_id=%d date=%s (elapsed=%v)",
		assignmentID, payload.WorkPackageID, payload.SupplierID, now, time.Since(start))

	return assignmentID, nil
}

func GetAllSuppliersByVerification(status string, limit int, offset int) ([]Supplier, int, error) {
	var suppliers []Supplier
	var totalCount int
	var (
		rows *sql.Rows
		err  error
	)

	if status == "3" {
		err = database.DB.QueryRow(constants.CountAllSuppliers).Scan(&totalCount)
		if err != nil {
			log.Printf("[ERROR] [GetAllSuppliersByVerification] Count query failed: %v", err)
			return suppliers, 0, err
		}
		rows, err = database.DB.Query(constants.GetAllSuppliers, limit, offset)
	} else {
		err = database.DB.QueryRow(constants.CountSuppliersByVerification, status).Scan(&totalCount)
		if err != nil {
			log.Printf("[ERROR] [GetAllSuppliersByVerification] Filtered count query failed: %v", err)
			return suppliers, 0, err
		}
		rows, err = database.DB.Query(constants.GetAllSuppliersByVerification, status, limit, offset)
	}
	if err != nil {
		log.Printf("[ERROR] [GetAllSuppliersByVerification] Query execution failed: %v", err)
		return suppliers, totalCount, err
	}
	defer rows.Close()

	for rows.Next() {
		var sup Supplier
		if err := rows.Scan(
			&sup.ID, &sup.CompanyName, &sup.City, &sup.State, &sup.ContactEmail, &sup.Phone,
			&sup.GSTNumber, &sup.MSMERegNumber, &sup.IsVerified, &sup.ISOStandard, &sup.PlantAreaSqFt,
			&sup.WorkerCount, &sup.Rating, &sup.CapabilitiesSummary, &sup.NDASigned, &sup.CreatedAt,
		); err != nil {
			log.Printf("[WARN] [GetAllSuppliersByVerification] Row scan error: %v", err)
			continue
		}
		suppliers = append(suppliers, sup)
	}
	if err := rows.Err(); err != nil {
		log.Printf("[ERROR] [GetAllSuppliersByVerification] Rows iteration error: %v", err)
		return suppliers, totalCount, err
	}

	return suppliers, totalCount, nil
}
