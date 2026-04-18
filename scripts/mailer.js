require('dotenv').config();
const nodemailer = require('nodemailer');

let emails = [];
const code = process.argv[2];

if (process.argv[3]) {
    const third = process.argv[3];
    if (third.startsWith('[')) {
        try {
            emails = JSON.parse(third);
        } catch (e) {
            console.error('Invalid JSON format for emails');
            process.exit(1);
        }
    } else {
        emails = process.argv.slice(3);
    }
}

emails = emails.filter(e => e && e.trim());

const config = {
    host: process.env.SMTP_HOST,
    port: parseInt(process.env.SMTP_PORT),
    user: process.env.SMTP_USER,
    pass: process.env.SMTP_PASS,
    from: process.env.SMTP_FROM,
    debug: process.env.SMTP_DEBUG === 'true'
};

console.log('[DEBUG] SMTP Config:', {
    host: config.host,
    port: config.port,
    user: config.user,
    passLength: config.pass ? config.pass.length : 0,
    from: config.from,
    debug: config.debug
});

async function sendMail() {
    if (config.debug) {
        emails.forEach(email => {
            console.log(`[DEBUG] Verification code for ${email}: ${code}`);
        });
        process.exit(0);
    }

    const transporter = nodemailer.createTransport({
        host: config.host,
        port: config.port,
        secure: config.port === 465,
        auth: {
            user: config.user,
            pass: config.pass,
        },
    });

    try {
        const results = await Promise.allSettled(
            emails.map(email =>
                transporter.sendMail({
                    from: `"EPL Hub" <${config.from}>`,
                    to: email.trim(),
                    subject: 'EPL Hub - verification code',
                    text: `Verification code for EPL Hub: ${code}`,
                    html: `<b>Verification code for EPL Hub: ${code}</b>`,
                })
            )
        );

        let successCount = 0;
        let failCount = 0;

        results.forEach((result, index) => {
            if (result.status === 'fulfilled') {
                successCount++;
                console.log(`Email sent successfully to ${emails[index]}`);
            } else {
                failCount++;
                console.error(`Failed to send email to ${emails[index]}: ${result.reason.message}`);
            }
        });

        if (failCount > 0) {
            console.error(`Sent: ${successCount}, Failed: ${failCount}`);
            process.exit(1);
        }
        console.log(`All ${successCount} emails sent successfully`);
    } catch (error) {
        console.error(`Failed to send emails: ${error.message}`);
        process.exit(1);
    }
}

sendMail();