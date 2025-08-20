import { Module } from '@nestjs/common';
import { NodemailerService } from './nodemailer.service';
import { ConfigModule, ConfigService } from '@nestjs/config';
import * as nodemailer from 'nodemailer';

@Module({
  providers: [
    NodemailerService,
    {
      provide: 'NODEMAILER_TRANSPORTER',
      useFactory: (config: ConfigService) => {
        const transporter = nodemailer.createTransport({
          host: config.get('SMTP_HOST'),
          port: Number(config.get('SMTP_PORT')),
          secure: true,
          auth: {
            user: config.get('SMTP_USER'),
            pass: config.get('SMTP_PASSWORD'),
          },
        });

        return transporter;
      },
      inject: [ConfigService],
    },
  ],
  imports: [ConfigModule],
  exports: [NodemailerService],
})
export class NodemailerModule {}
