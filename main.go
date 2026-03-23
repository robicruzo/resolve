package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type DeployInput struct {
	techName        string
	ticketNumber    string
	stockNumber     string
	location        string
	oldTag          string
	newTag          string
	machineType     string
	onedriveSynced  bool
	dataCopied      string
	printers        string
	drives          string
	specialSoftware string
	gpupdateResult  string
	certCheck       bool
	appsSignedIn    string
	bookmarksMoved  string
	peripherals     string
	foxnet          bool
	bitlocker       bool
	paperwork       bool
	extraSteps      string
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Resolve Draft Assistant")
	fmt.Println("Answer the following prompts. Leave blank to skip a field.")

	input := DeployInput{}
	input.techName = ask(reader, "Your name (used in narrative): ")
	input.ticketNumber = ask(reader, "Ticket number: ")
	input.stockNumber = ask(reader, "Stock tracking reservation # (ex: 45674): ")
	input.location = ask(reader, "Deployment location / room: ")
	input.oldTag = ask(reader, "Old machine tag #: ")
	input.newTag = ask(reader, "New machine tag #: ")
	input.machineType = ask(reader, "Device type (laptop, AIO, desktop, etc.): ")
	input.onedriveSynced = askYesNo(reader, "Was OneDrive already syncing on the old machine? (y/n): ")
	input.dataCopied = ask(reader, "List any data you copied (bookmarks, downloads, signatures, etc.): ")
	input.printers = ask(reader, "List printers mapped (format: dns - model; separate multiples with commas): ")
	input.drives = ask(reader, "List network drives mapped (letter - path): ")
	input.specialSoftware = ask(reader, "Special software or installs (Argos, AutoCAD, etc.): ")
	input.gpupdateResult = ask(reader, "gpupdate / certificate notes: ")
	input.certCheck = askYesNo(reader, "Confirmed user certificate after gpupdate? (y/n): ")
	input.appsSignedIn = ask(reader, "Apps user signed into (OneDrive, Adobe, Zoom, Outlook, etc.): ")
	input.bookmarksMoved = ask(reader, "What browser data or signatures were imported?: ")
	input.peripherals = ask(reader, "Peripherals installed / tested (scanners, docks, monitors): ")
	input.foxnet = askYesNo(reader, "Connected to FoxNet or Wi-Fi? (y/n): ")
	input.bitlocker = askYesNo(reader, "User changed BitLocker PIN? (y/n): ")
	input.paperwork = askYesNo(reader, "Paperwork completed / stock tracking updated? (y/n): ")
	input.extraSteps = ask(reader, "Additional notes (DBAN card, restocking, etc.): ")

	fmt.Println("\n--- Resolution Draft ---\n")
	fmt.Println(buildNarrative(input))
}

func ask(reader *bufio.Reader, prompt string) string {
	fmt.Print(prompt)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

func askYesNo(reader *bufio.Reader, prompt string) bool {
	answer := strings.ToLower(ask(reader, prompt))
	return answer == "y" || answer == "yes"
}

func buildNarrative(in DeployInput) string {
	var b strings.Builder

	if in.stockNumber != "" {
		fmt.Fprintf(&b, "I reserved #%s under my name on stock tracking. ", in.stockNumber)
	}
	if in.location != "" {
		fmt.Fprintf(&b, "I picked up all required equipment from MA and headed to the deploy in %s. ", in.location)
	}
	if in.oldTag != "" || in.newTag != "" {
		fmt.Fprintf(&b, "The new %s %s replaced old machine %s. ", nounOrDefault(in.machineType, "machine"), tagText(in.newTag), tagText(in.oldTag))
	}

	if in.onedriveSynced {
		b.WriteString("On the old machine I confirmed OneDrive was already syncing. ")
	} else {
		b.WriteString("On the old machine I copied the user's profile data because OneDrive was not syncing. ")
	}

	if in.dataCopied != "" {
		fmt.Fprintf(&b, "I copied %s to a temporary location. ", in.dataCopied)
	}

	if in.printers != "" {
		fmt.Fprintf(&b, "User was mapped to the following printers: %s. ", in.printers)
	}

	if in.drives != "" {
		fmt.Fprintf(&b, "User's network drives were mapped (%s). ", in.drives)
	}

	if in.specialSoftware != "" {
		fmt.Fprintf(&b, "Installed or verified special software: %s. ", in.specialSoftware)
	}

	if in.ticketNumber != "" {
		fmt.Fprintf(&b, "Ticket %s notes: ", in.ticketNumber)
	}

	if in.gpupdateResult != "" {
		fmt.Fprintf(&b, "%s. ", in.gpupdateResult)
	}

	if in.certCheck {
		b.WriteString("Verified the user's Marist certificate after running gpupdate. ")
	}

	if in.appsSignedIn != "" {
		fmt.Fprintf(&b, "User signed into %s. ", in.appsSignedIn)
	}

	if in.bookmarksMoved != "" {
		fmt.Fprintf(&b, "I imported %s onto the new machine. ", in.bookmarksMoved)
	}

	if in.peripherals != "" {
		fmt.Fprintf(&b, "Installed or tested peripherals: %s. ", in.peripherals)
	}

	if in.foxnet {
		b.WriteString("Connected the new device to FoxNet. ")
	}

	if in.bitlocker {
		b.WriteString("User changed their BitLocker PIN and confirmed boot. ")
	}

	if in.paperwork {
		b.WriteString("User signed stock tracking paperwork, replacement spreadsheet updated, and old hardware was returned with DBAN card. ")
	}

	if in.extraSteps != "" {
		fmt.Fprintf(&b, "%s. ", in.extraSteps)
	}

	if in.techName != "" {
		fmt.Fprintf(&b, "%s deployed the new system and ensured all paperwork was filed correctly.", in.techName)
	}

	return strings.TrimSpace(b.String())
}

func nounOrDefault(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func tagText(tag string) string {
	tag = strings.TrimSpace(tag)
	if tag == "" {
		return ""
	}
	return fmt.Sprintf("tag #%s", tag)
}
