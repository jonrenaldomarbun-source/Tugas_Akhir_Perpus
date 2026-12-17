package web

import "embed"

// StaticFS menyematkan seluruh aset statis (CSS, JS, gambar) ke dalam binary Go
// agar tetap tersedia di lingkungan serverless seperti Vercel.
//
//go:embed static
var StaticFS embed.FS

// TemplatesFS menyematkan seluruh template HTML ke dalam binary Go.
//
//go:embed templates
var TemplatesFS embed.FS

