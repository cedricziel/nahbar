-- Office staff edit the master data printed on letters and invoices: name,
-- address and contact. Slug, modules and office location stay with the operator.
GRANT UPDATE (name, street, zip, city, phone, email) ON tenants TO matthias_app;
