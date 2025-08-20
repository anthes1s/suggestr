import { Inject, Injectable } from '@nestjs/common';
import { Transporter } from 'nodemailer';
import Mail from 'nodemailer/lib/mailer';

@Injectable()
export class NodemailerService {
  constructor(
    @Inject('NODEMAILER_TRANSPORTER') private readonly transporter: Transporter,
  ) {}

  async send(options: Mail.Options) {
    try {
      const whatever = await this.transporter.sendMail(options);
      return true;
    } catch (err) {
      console.error(err);
      return false;
    }
  }
}
