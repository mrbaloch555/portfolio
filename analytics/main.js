const fs = require("fs");
const fetch = require("node-fetch");

function readFile() {
    let data = fs.readFileSync("./data.json", "utf-8");
    return JSON.parse(data);
}

async function getIpAddress(data) {
    const results = []
    for (let elem of data) {
        const uri = `https://api.hostip.info/get_html.php?ip=${elem.ip}&position=true`;
        const response = await fetch(uri);
        const result = await response.text();
        console.log(result); // Print the API response text
        
        // Parse the text response to extract relevant information
        const lines = result.split("\n");
        const ipAddressLine = lines.find(line => line.startsWith("IP:"));
        const countryLine = lines.find(line => line.startsWith("Country:"));
        const cityLine = lines.find(line => line.startsWith("City:"));
        const latitudeLine = lines.find(line => line.startsWith("Latitude:"));
        const longitudeLine = lines.find(line => line.startsWith("Longitude:"));
        
        if (ipAddressLine && countryLine && cityLine && latitudeLine && longitudeLine) {
            const ipAddress = ipAddressLine.split(": ")[1];
            const country = countryLine.split(": ")[1];
            const city = cityLine.split(": ")[1];
            const latitude = parseFloat(latitudeLine.split(": ")[1]);
            const longitude = parseFloat(longitudeLine.split(": ")[1]);
            
            results.push({
                IPInfo: {
                    Country: country,
                    City: city,
                    Latitude: latitude,
                    Longitude: longitude,
                    IP: ipAddress
                },
                time: elem.time
            });
            
        } else {
            console.log("Error: Missing data in API response");
        }
    }
    return results;
}

async function main() {
    let data = readFile();
    const result = await getIpAddress(data);
    fs.writeFileSync("output.json", JSON.stringify(result))
}

main().catch(error => console.error(error));

